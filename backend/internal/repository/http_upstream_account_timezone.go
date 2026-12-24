package repository

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

// accountTimezoneViewTTL is how long a saved request_timezone may take to apply.
// Without it every upstream send fetches and decodes the full account snapshot
// (credentials included) before the request leaves, even with the feature unused.
const accountTimezoneViewTTL = 10 * time.Second

type cachedAccountTimezoneView struct {
	account *service.Account
	expires time.Time
}

type accountTimezoneLookup struct {
	views    sync.Map // account ID -> cachedAccountTimezoneView
	cache    service.SchedulerCache
	accounts service.AccountRepository
	resolve  func(context.Context, string) string
}

// Keep the concrete transport (and its optional routing interfaces) intact.
func NewHTTPUpstreamWithAccountTimezone(cfg *config.Config, cache service.SchedulerCache, accounts service.AccountRepository, prober service.ProxyExitInfoProber) service.HTTPUpstream {
	return newHTTPUpstreamWithTimezones(cfg, nil, newAccountTimezoneLookup(cache, accounts, prober))
}

// ProvideHTTPUpstreamWithAccountTimezone combines account timezone binding with
// the admin-configurable OpenAI response-header timeout.
func ProvideHTTPUpstreamWithAccountTimezone(cfg *config.Config, settings *service.SettingService, cache service.SchedulerCache, accounts service.AccountRepository, prober service.ProxyExitInfoProber) service.HTTPUpstream {
	return provideHTTPUpstream(cfg, settings, newAccountTimezoneLookup(cache, accounts, prober))
}

func newAccountTimezoneLookup(cache service.SchedulerCache, accounts service.AccountRepository, prober service.ProxyExitInfoProber) *accountTimezoneLookup {
	return &accountTimezoneLookup{cache: cache, accounts: accounts, resolve: service.NewAccountRequestTimezoneResolver(prober)}
}

func headerValueCI(h http.Header, name string) string {
	if h == nil {
		return ""
	}
	if v := h.Get(name); v != "" {
		return v
	}
	for key, values := range h {
		if strings.EqualFold(key, name) && len(values) > 0 {
			return values[0]
		}
	}
	return ""
}

func (s *httpUpstreamService) bindAccountTimezone(req *http.Request, accountID int64) *http.Request {
	if s.accountTimezones == nil || req == nil || accountID <= 0 || req.Method != http.MethodPost || !strings.HasPrefix(strings.ToLower(headerValueCI(req.Header, "Content-Type")), "application/json") {
		return req
	}
	lookup := s.accountTimezones
	if value, ok := lookup.views.Load(accountID); ok {
		if view, ok := value.(cachedAccountTimezoneView); ok && time.Now().Before(view.expires) {
			return service.WithAccountRequestTimezone(req, view.account, lookup.resolve)
		}
	}
	var account *service.Account
	if lookup.cache != nil {
		account, _ = lookup.cache.GetAccount(req.Context(), accountID)
	}
	if account == nil && lookup.accounts != nil {
		var err error
		account, err = lookup.accounts.GetByID(req.Context(), accountID)
		if err != nil {
			slog.Debug("request timezone account lookup failed", "account_id", accountID)
			return req
		}
	}
	if account == nil {
		return req
	}
	view := service.AccountRequestTimezoneView(account)
	lookup.views.Store(accountID, cachedAccountTimezoneView{account: view, expires: time.Now().Add(accountTimezoneViewTTL)})
	return service.WithAccountRequestTimezone(req, view, lookup.resolve)
}
