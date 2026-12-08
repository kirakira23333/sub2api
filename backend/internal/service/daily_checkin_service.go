package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
)

const dailyCheckinSettingsKey = "daily_checkin_settings"

type DailyCheckinRules struct {
	Reward    float64 `json:"reward"`
	ResetTime string  `json:"reset_time"`
}

type DailyCheckinConfig struct {
	DailyCheckinRules
	Timezone string `json:"timezone"`
	Enabled  bool   `json:"enabled"`
}

type DailyCheckinStatus struct {
	DailyCheckinConfig
	CheckedIn bool      `json:"checked_in"`
	NextReset time.Time `json:"next_reset"`
}

type DailyCheckinService struct {
	db       *sql.DB
	settings SettingRepository
	billing  *BillingCacheService
	auth     APIKeyAuthCacheInvalidator
}

func NewDailyCheckinService(db *sql.DB, settings SettingRepository, billing *BillingCacheService, auth APIKeyAuthCacheInvalidator) *DailyCheckinService {
	return &DailyCheckinService{db: db, settings: settings, billing: billing, auth: auth}
}

func (s *DailyCheckinService) Config(ctx context.Context) (*DailyCheckinConfig, error) {
	values, err := s.settings.GetMultiple(ctx, []string{dailyCheckinSettingsKey, SettingKeyDailyCheckinEnabled})
	if err != nil {
		return nil, err
	}
	cfg := &DailyCheckinConfig{DailyCheckinRules: DailyCheckinRules{ResetTime: "00:00"}}
	if raw := values[dailyCheckinSettingsKey]; raw != "" {
		if err := json.Unmarshal([]byte(raw), cfg); err != nil {
			return nil, err
		}
	}
	cfg.Enabled = values[SettingKeyDailyCheckinEnabled] == "true"
	cfg.Timezone = timezone.Location().String()
	return cfg, nil
}

func (s *DailyCheckinService) SaveConfig(ctx context.Context, cfg DailyCheckinRules) error {
	_, fraction, _ := strings.Cut(strconv.FormatFloat(cfg.Reward, 'f', -1, 64), ".")
	if !(cfg.Reward >= 0 && cfg.Reward < 1e12) || len(fraction) > 8 {
		return infraerrors.BadRequest("CHECKIN_REWARD_INVALID", "签到金额须为非负数，整数最多 12 位，小数最多 8 位")
	}
	if _, err := time.Parse("15:04", cfg.ResetTime); err != nil {
		return infraerrors.BadRequest("CHECKIN_RESET_INVALID", "请选择有效的每日重置时间")
	}
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return s.settings.Set(ctx, dailyCheckinSettingsKey, string(data))
}

func checkinPeriod(now time.Time, resetTime string) (time.Time, time.Time, error) {
	clock, err := time.Parse("15:04", resetTime)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	start := time.Date(now.Year(), now.Month(), now.Day(), clock.Hour(), clock.Minute(), 0, 0, now.Location())
	if now.Before(start) {
		start = start.AddDate(0, 0, -1)
	}
	return start, start.AddDate(0, 0, 1), nil
}

func (s *DailyCheckinService) Status(ctx context.Context, userID int64) (*DailyCheckinStatus, error) {
	cfg, err := s.Config(ctx)
	if err != nil {
		return nil, err
	}
	start, next, err := checkinPeriod(timezone.Now(), cfg.ResetTime)
	if err != nil {
		return nil, err
	}
	status := &DailyCheckinStatus{DailyCheckinConfig: *cfg, NextReset: next}
	if !cfg.Enabled {
		return status, nil
	}
	err = s.db.QueryRowContext(ctx, `SELECT EXISTS (
		SELECT 1 FROM daily_checkins WHERE user_id = $1 AND period_date = $2
	)`, userID, start.Format("2006-01-02")).Scan(&status.CheckedIn)
	return status, err
}

func (s *DailyCheckinService) Claim(ctx context.Context, userID int64) (*DailyCheckinStatus, error) {
	cfg, err := s.Config(ctx)
	if err != nil {
		return nil, err
	}
	if !cfg.Enabled {
		return nil, infraerrors.Forbidden("CHECKIN_DISABLED", "每日签到已关闭")
	}
	if cfg.Reward <= 0 {
		return nil, infraerrors.BadRequest("CHECKIN_REWARD_UNSET", "管理员尚未设置签到奖励")
	}
	start, next, err := checkinPeriod(timezone.Now(), cfg.ResetTime)
	if err != nil {
		return nil, err
	}
	// Only the request that inserts the claim can credit the balance.
	result, err := s.db.ExecContext(ctx, `WITH claim AS (
		INSERT INTO daily_checkins (user_id, period_date, reward) VALUES ($1, $2, $3)
		ON CONFLICT (user_id, period_date) DO NOTHING RETURNING user_id, reward
	) UPDATE users SET balance = balance + claim.reward, updated_at = NOW()
	FROM claim WHERE users.id = claim.user_id`, userID, start.Format("2006-01-02"), cfg.Reward)
	if err != nil {
		return nil, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, infraerrors.Conflict("CHECKIN_ALREADY_CLAIMED", "本次签到已经领取")
	}
	cacheCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	s.auth.InvalidateAuthCacheByUserID(cacheCtx, userID)
	_ = s.billing.InvalidateUserBalance(cacheCtx, userID)
	return &DailyCheckinStatus{DailyCheckinConfig: *cfg, CheckedIn: true, NextReset: next}, nil
}
