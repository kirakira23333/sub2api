package service

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// Only disposable log tables can be deleted through the database cleanup API.
var databaseCleanupColumns = map[string]string{
	"ops_error_logs":                "created_at",
	"ops_ingress_reject_aggregates": "bucket_start",
	"ops_alert_events":              "created_at",
	"ops_system_logs":               "created_at",
	"ops_system_log_cleanup_audits": "created_at",
	"ops_system_metrics":            "created_at",
	"ops_metrics_hourly":            "bucket_start",
	"ops_metrics_daily":             "bucket_date",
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
	db *sql.DB
}

func NewDatabaseCleanupService(db *sql.DB) *DatabaseCleanupService {
	return &DatabaseCleanupService{db: db}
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
	defer rows.Close()
	for rows.Next() {
		var table DatabaseTableUsage
		if err := rows.Scan(&table.Name, &table.Bytes); err != nil {
			return nil, err
		}
		_, table.Cleanable = databaseCleanupColumns[table.Name]
		table.Cleanable = table.Cleanable || table.Name == "usage_logs"
		if table.Cleanable {
			result.CleanableBytes += table.Bytes
		}
		result.Tables = append(result.Tables, table)
	}
	return result, rows.Err()
}

func (s *DatabaseCleanupService) CleanBatch(ctx context.Context, table string, before time.Time) (int64, error) {
	column, ok := databaseCleanupColumns[table]
	if !ok {
		return 0, infraerrors.BadRequest("DATABASE_TABLE_PROTECTED", "该数据类型不能通过此接口清理")
	}
	if before.IsZero() || before.After(time.Now()) {
		return 0, infraerrors.BadRequest("DATABASE_CUTOFF_INVALID", "清理截止时间不能晚于当前时间")
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	// Identifiers come exclusively from databaseCleanupColumns.
	query := fmt.Sprintf(`WITH batch AS MATERIALIZED (
		SELECT tableoid, ctid FROM public.%[1]s WHERE %[2]s < $1 LIMIT 5000 FOR UPDATE
	) DELETE FROM public.%[1]s t USING batch b WHERE (t.tableoid, t.ctid) = (b.tableoid, b.ctid)`, table, column)
	result, err := s.db.ExecContext(ctx, query, before)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
