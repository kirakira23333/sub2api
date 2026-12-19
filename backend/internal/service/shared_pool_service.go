package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	gocache "github.com/patrickmn/go-cache"
	"golang.org/x/sync/errgroup"
)

const sharedPoolGroupsKey = "shared_pool_group_ids"

type SharedPoolConfig struct {
	Enabled  bool    `json:"enabled"`
	GroupIDs []int64 `json:"group_ids" binding:"dive,gt=0"`
}

type SharedPoolAccount struct {
	ID        int64    `json:"id"`
	Name      string   `json:"name"`
	Available bool     `json:"available"`
	Balance   *float64 `json:"balance"`
}

type SharedPoolGroup struct {
	ID                  int64               `json:"id"`
	Name                string              `json:"name"`
	AccountCount        int                 `json:"account_count"`
	AvailableCount      int                 `json:"available_count"`
	Balance             *float64            `json:"balance"`
	UnknownBalanceCount int                 `json:"unknown_balance_count"`
	Accounts            []SharedPoolAccount `json:"accounts,omitempty"`
}

type sharedPoolBalance struct {
	Amount *float64
	Valid  *bool
}

type SharedPoolService struct {
	settings  SettingRepository
	groups    GroupRepository
	accounts  AccountRepository
	transport *AccountTestService
	balances  *gocache.Cache
}

func NewSharedPoolService(settings SettingRepository, groups GroupRepository, accounts AccountRepository, transport *AccountTestService) *SharedPoolService {
	return &SharedPoolService{settings: settings, groups: groups, accounts: accounts, transport: transport, balances: gocache.New(time.Minute, time.Minute)}
}

func (s *SharedPoolService) Config(ctx context.Context) (*SharedPoolConfig, error) {
	values, err := s.settings.GetMultiple(ctx, []string{SettingKeySharedPoolEnabled, sharedPoolGroupsKey})
	if err != nil {
		return nil, err
	}
	cfg := &SharedPoolConfig{Enabled: values[SettingKeySharedPoolEnabled] == "true", GroupIDs: []int64{}}
	if raw := values[sharedPoolGroupsKey]; raw != "" {
		if err := json.Unmarshal([]byte(raw), &cfg.GroupIDs); err != nil {
			return nil, err
		}
	}
	return cfg, nil
}

func (s *SharedPoolService) SaveConfig(ctx context.Context, cfg SharedPoolConfig) error {
	data, err := json.Marshal(cfg.GroupIDs)
	if err != nil {
		return err
	}
	return s.settings.Set(ctx, sharedPoolGroupsKey, string(data))
}

func (s *SharedPoolService) Status(ctx context.Context, details bool) ([]SharedPoolGroup, error) {
	result := []SharedPoolGroup{}
	cfg, err := s.Config(ctx)
	if err != nil || !cfg.Enabled || len(cfg.GroupIDs) == 0 {
		return result, err
	}
	groups, err := s.groups.ListActive(ctx)
	if err != nil {
		return nil, err
	}
	selected := []int64{}
	for _, group := range groups {
		if slices.Contains(cfg.GroupIDs, group.ID) {
			selected = append(selected, group.ID)
			result = append(result, SharedPoolGroup{ID: group.ID, Name: group.Name})
		}
	}
	ids, err := s.groups.GetAccountIDsByGroupIDs(ctx, selected)
	if err != nil {
		return nil, err
	}
	accounts, err := s.accounts.GetByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	rows := make([]SharedPoolAccount, len(accounts))
	var pending errgroup.Group
	pending.SetLimit(4)
	for i, account := range accounts {
		pending.Go(func() error {
			balance := s.accountBalance(ctx, account)
			rows[i] = SharedPoolAccount{
				ID: account.ID, Name: account.Name, Balance: balance.Amount,
				Available: account.IsSchedulable() && (balance.Valid == nil || *balance.Valid),
			}
			return nil
		})
	}
	_ = pending.Wait()
	for i := range result {
		group := &result[i]
		for j, account := range accounts {
			if !slices.Contains(account.GroupIDs, group.ID) {
				continue
			}
			row := rows[j]
			group.AccountCount++
			if row.Available {
				group.AvailableCount++
			}
			if row.Balance == nil {
				group.UnknownBalanceCount++
			} else {
				if group.Balance == nil {
					group.Balance = new(float64)
				}
				*group.Balance += *row.Balance
			}
			if details {
				group.Accounts = append(group.Accounts, row)
			}
		}
	}
	return result, nil
}

func (s *SharedPoolService) accountBalance(ctx context.Context, account *Account) sharedPoolBalance {
	if account.Type != AccountTypeAPIKey {
		return sharedPoolBalance{}
	}
	key := fmt.Sprintf("%d:%d", account.ID, account.UpdatedAt.UnixNano())
	cached, _ := s.balances.Get(key)
	if balance, ok := cached.(sharedPoolBalance); ok {
		return balance
	}
	balance, err := s.fetchBalance(ctx, account)
	if err != nil {
		balance = sharedPoolBalance{}
	}
	s.balances.SetDefault(key, balance)
	return balance
}

func (s *SharedPoolService) fetchBalance(ctx context.Context, account *Account) (sharedPoolBalance, error) {
	var balance sharedPoolBalance
	baseURL := account.GetCredential("base_url")
	if account.RoutesProtocolByInbound() && account.IsAdaptiveAPIProtocol() {
		baseURL = account.GetCNProtocolBaseURL(APIProtocolChatCompletions)
	}
	baseURL, err := s.transport.validateUpstreamBaseURL(baseURL)
	if err != nil {
		return balance, err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	ctx = WithHTTPUpstreamRedirectsDisabled(ctx)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, buildOpenAIEndpointURL(baseURL, "/v1/usage"), nil)
	if err != nil {
		return balance, err
	}
	req.Header.Set("Authorization", "Bearer "+account.GetCredential("api_key"))
	req.Header.Set("Accept", "application/json")
	account.ApplyHeaderOverrides(ctx, req.Header)
	proxyURL := ""
	if account.ProxyID != nil {
		if account.Proxy == nil {
			return balance, fmt.Errorf("account proxy is unavailable")
		}
		proxyURL = account.Proxy.URL()
	}
	var profile *tlsfingerprint.Profile
	if s.transport.tlsFPProfileService != nil {
		profile = s.transport.tlsFPProfileService.ResolveTLSProfile(account)
	}
	resp, err := s.transport.httpUpstream.DoWithTLS(req, proxyURL, account.ID, account.Concurrency, profile)
	if err != nil {
		return balance, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return balance, fmt.Errorf("upstream usage returned %d", resp.StatusCode)
	}
	var usage struct {
		Balance   *float64 `json:"balance"`
		Remaining *float64 `json:"remaining"`
		IsValid   *bool    `json:"isValid"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&usage); err != nil {
		return balance, err
	}
	balance.Valid = usage.IsValid
	balance.Amount = usage.Balance
	if balance.Amount == nil && usage.Remaining != nil && *usage.Remaining >= 0 {
		balance.Amount = usage.Remaining
	}
	return balance, nil
}
