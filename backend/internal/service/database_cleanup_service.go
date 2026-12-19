package service

import (
	"context"
	"database/sql"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

// Only disposable log tables can be deleted through the database cleanup API.
var databaseCleanupTables = map[string][]string{
	"usage_logs": {
		"public.usage_logs", "public.billing_usage_entries",
		"public.usage_dashboard_hourly", "public.usage_dashboard_daily",
		"public.usage_dashboard_hourly_users", "public.usage_dashboard_daily_users",
		"public.usage_group_daily_rollups",
	},
	"ops_error_logs":                {"public.ops_error_logs"},
	"ops_ingress_reject_aggregates": {"public.ops_ingress_reject_aggregates"},
	"ops_alert_events":              {"public.ops_alert_events"},
	"ops_system_logs":               {"public.ops_system_logs"},
	"ops_system_log_cleanup_audits": {"public.ops_system_log_cleanup_audits"},
	"ops_system_metrics":            {"public.ops_system_metrics"},
	"ops_metrics_hourly":            {"public.ops_metrics_hourly"},
	"ops_metrics_daily":             {"public.ops_metrics_daily"},
}

var databaseCleanupTimeColumns = map[string]string{
	"usage_logs": "created_at", "ops_error_logs": "created_at",
	"ops_ingress_reject_aggregates": "bucket_start", "ops_alert_events": "created_at",
	"ops_system_logs": "created_at", "ops_system_log_cleanup_audits": "created_at",
	"ops_system_metrics": "created_at", "ops_metrics_hourly": "bucket_start", "ops_metrics_daily": "bucket_date",
}

type DatabaseTableUsage struct {
	Name      string `json:"name"`
	Bytes     int64  `json:"bytes"`
	Cleanable bool   `json:"cleanable"`
}

type DatabaseUsage struct {
	TotalBytes     int64                `json:"total_bytes"`
	CleanableBytes int64                `json:"cleanable_bytes"`
	Tables         []DatabaseTableUsage `json:"tables"`
}

type DatabaseCleanupService struct {
	db        *sql.DB
	dashboard *DashboardAggregationService
}

func NewDatabaseCleanupService(db *sql.DB, dashboard *DashboardAggregationService) *DatabaseCleanupService {
	return &DatabaseCleanupService{db: db, dashboard: dashboard}
}

func (s *DatabaseCleanupService) Usage(ctx context.Context) (*DatabaseUsage, error) {
	result := &DatabaseUsage{Tables: []DatabaseTableUsage{}}
	if err := s.db.QueryRowContext(ctx, "SELECT pg_database_size(current_database())").Scan(&result.TotalBytes); err != nil {
		return nil, err
	}
	// Count partitions under their logical table, including indexes and TOAST.
	rows, err := s.db.QueryContext(ctx, `SELECT
		CASE WHEN n.nspname = 'public' THEN r.relname::text ELSE format('%I.%I', n.nspname, r.relname) END,
		sum(pg_total_relation_size(t.relid))::bigint AS bytes
		FROM pg_statio_user_tables t
		JOIN pg_class r ON r.oid = coalesce(pg_partition_root(t.relid), t.relid)
		JOIN pg_namespace n ON n.oid = r.relnamespace
		GROUP BY n.nspname, r.relname ORDER BY bytes DESC, 1`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	groups := make(map[string]string)
	for name, tables := range databaseCleanupTables {
		for _, table := range tables {
			groups[strings.TrimPrefix(table, "public.")] = name
		}
	}
	positions := make(map[string]int)
	for rows.Next() {
		var table DatabaseTableUsage
		if err := rows.Scan(&table.Name, &table.Bytes); err != nil {
			return nil, err
		}
		if group, ok := groups[table.Name]; ok {
			table.Name = group
			table.Cleanable = true
			result.CleanableBytes += table.Bytes
		}
		if i, ok := positions[table.Name]; ok {
			result.Tables[i].Bytes += table.Bytes
			continue
		}
		positions[table.Name] = len(result.Tables)
		result.Tables = append(result.Tables, table)
	}
	return result, rows.Err()
}

func (s *DatabaseCleanupService) Clean(ctx context.Context, selected []string, mode string) (int64, error) {
	if len(selected) == 0 {
		return 0, infraerrors.BadRequest("DATABASE_SELECTION_EMPTY", "请选择要清空的数据类型")
	}
	var tables []string
	for _, name := range selected {
		targets, ok := databaseCleanupTables[name]
		if !ok {
			return 0, infraerrors.BadRequest("DATABASE_TABLE_PROTECTED", "该数据类型不能通过此接口清理")
		}
		tables = append(tables, targets...)
	}

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if mode == "seven_days" {
		cutoff := time.Now().Add(-7 * 24 * time.Hour)
		var deleted int64
		for _, name := range selected {
			if name == "usage_logs" {
				// Recompute also after an interrupted batch, as earlier batches have committed.
				defer func() {
					if err := s.dashboard.TriggerRecomputeRange(time.Unix(0, 0), cutoff); err != nil {
						logger.LegacyPrintf("service.database_cleanup", "recompute usage after cleanup: %v", err)
					}
				}()
			}
			n, err := opsCleanupRunOne(ctx, s.db, false, cutoff, "public."+name,
				databaseCleanupTimeColumns[name], name == "ops_metrics_daily", opsCleanupBatchSize)
			deleted += n
			if err != nil {
				return deleted, err
			}
		}
		return deleted, nil
	}
	if mode != "all" {
		return 0, infraerrors.BadRequest("DATABASE_CLEANUP_MODE_INVALID", "请选择清空所选或清理七天前")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, "SET LOCAL lock_timeout = '3s'"); err != nil {
		return 0, err
	}
	// Lock before counting so concurrent writes cannot change the reported deletion count.
	if _, err := tx.ExecContext(ctx, "LOCK TABLE "+strings.Join(tables, ", ")+" IN ACCESS EXCLUSIVE MODE"); err != nil {
		return 0, err
	}
	var deleted int64
	for _, name := range selected {
		targets := databaseCleanupTables[name]
		n, err := truncateLogTables(ctx, tx, targets[0], targets[1:]...)
		if err != nil {
			return 0, err
		}
		deleted += n
		if name == "usage_logs" {
			// TRUNCATE does not fire the usage_logs DELETE trigger. Cancel any old rollup build.
			if _, err := tx.ExecContext(ctx, `UPDATE public.usage_group_rollup_state
				SET closed_before = '1970-01-01', building_until = NULL,
				build_dirty_from = NULL, updated_at = NOW() WHERE id = 1`); err != nil {
				return 0, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return deleted, nil
}
