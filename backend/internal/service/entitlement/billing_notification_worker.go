package entitlement

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	pond "github.com/alitto/pond/v2"
	slog "log/slog"
	sync "sync"
	atomic "sync/atomic"
	time "time"
)

const (
	UsageNotificationWorkers   = 4
	UsageNotificationQueueSize = 128
	UsageNotificationTimeout   = 30 * time.Second
)

// Notification work is best effort and must not create an unbounded queue or
// compete with committed-charge persistence for usage workers. A task includes
// both settings reads and email delivery, including all quota dimensions.
type UsageNotificationWorker struct {
	pool            pond.Pool
	ctx             context.Context
	cancel          context.CancelFunc
	stopOnce        sync.Once
	InternalDropped atomic.Uint64 `json:"-" yaml:"-" xml:"-"`
	lastDropLog     atomic.Int64
}

func NewUsageNotificationWorker() *UsageNotificationWorker {
	ctx, cancel := context.WithCancel(context.Background())
	return &UsageNotificationWorker{
		pool:   pond.NewPool(UsageNotificationWorkers, pond.WithQueueSize(UsageNotificationQueueSize)),
		ctx:    ctx,
		cancel: cancel,
	}
}

func (w *UsageNotificationWorker) InternalSubmit(task func(context.Context)) bool {
	if w == nil || task == nil {
		return false
	}
	_, accepted := w.pool.TrySubmit(func() {
		if w.ctx.Err() != nil {
			return
		}
		ctx, cancel := context.WithTimeout(w.ctx, UsageNotificationTimeout)
		defer cancel()
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Error("panic in usage notification", "recover", recovered)
			}
		}()
		task(ctx)
	})
	if !accepted {
		count := w.InternalDropped.Add(1)
		now := time.Now().UnixNano()
		last := w.lastDropLog.Load()
		if now-last >= int64(5*time.Second) && w.lastDropLog.CompareAndSwap(last, now) {
			slog.Warn("usage notification queue unavailable; notification skipped", "dropped_total", count)
		}
	}
	return accepted
}

func (w *UsageNotificationWorker) InternalStop() {
	if w == nil {
		return
	}
	w.stopOnce.Do(func() {
		// Cancel settings reads and discard queued notifications during shutdown.
		// Active SMTP calls also have their own dial and I/O deadlines.
		w.cancel()
		w.pool.StopAndWait()
	})
}

func (s *BalanceNotifyService) SubmitUsageNotifications(p *svc_contracts.PostUsageBillingParams, deps *BillingDeps, result *UsageBillingApplyResult) {
	if s == nil || s.usageNotifications == nil || p == nil || p.Cost == nil {
		return
	}
	balanceEnabled := !p.IsSubscriptionBill && p.Cost.ActualCost > 0 && s.canNotifyBalance(p.User)
	quotaEnabled := p.Cost.TotalCost > 0 && p.Account != nil && p.Account.SupportsAccountQuota() && p.Account.HasAnyQuotaLimit()
	if !balanceEnabled && !quotaEnabled {
		return
	}
	s.usageNotifications.InternalSubmit(func(ctx context.Context) {
		notifyBalanceLow(ctx, p, deps, result)
		if ctx.Err() == nil {
			NotifyAccountQuota(ctx, p, deps, result)
		}
	})
}

// Stop cancels notification work and waits for the bounded workers to exit.
// Billing persistence belongs to usage tasks and is never dropped here.
func (s *BalanceNotifyService) Stop() {
	if s != nil {
		s.usageNotifications.InternalStop()
	}
}
