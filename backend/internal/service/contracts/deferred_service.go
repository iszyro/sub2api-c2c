package contracts

import (
	context "context"
	log "log"
	sync "sync"
	time "time"
)

// DeferredService provides deferred batch update functionality
type DeferredService struct {
	InternalAccountRepo AccountRepository   `json:"-" yaml:"-" xml:"-"`
	TimingWheel         *TimingWheelService `json:"-" yaml:"-" xml:"-"`
	Interval            time.Duration       `json:"-" yaml:"-" xml:"-"`

	LastUsedUpdates sync.Map `json:"-" yaml:"-" xml:"-"`
}

// Start starts the deferred service
func (s *DeferredService) Start() {
	s.TimingWheel.ScheduleRecurring("deferred:last_used", s.Interval, s.flushLastUsed)
	log.Printf("[DeferredService] Started (interval: %v)", s.Interval)
}

// Stop stops the deferred service
func (s *DeferredService) Stop() {
	s.TimingWheel.Cancel("deferred:last_used")
	s.flushLastUsed()
	log.Printf("[DeferredService] Service stopped")
}

func (s *DeferredService) ScheduleLastUsedUpdate(accountID int64) {
	s.LastUsedUpdates.Store(accountID, time.Now())
}

func (s *DeferredService) flushLastUsed() {
	updates := make(map[int64]time.Time)
	s.LastUsedUpdates.Range(func(key, value any) bool {
		id, ok := key.(int64)
		if !ok {
			return true
		}
		ts, ok := value.(time.Time)
		if !ok {
			return true
		}
		updates[id] = ts
		s.LastUsedUpdates.Delete(key)
		return true
	})

	if len(updates) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.InternalAccountRepo.BatchUpdateLastUsed(ctx, updates); err != nil {
		log.Printf("[DeferredService] BatchUpdateLastUsed failed (%d accounts): %v", len(updates), err)
		for id, ts := range updates {
			s.LastUsedUpdates.Store(id, ts)
		}
	} else {
		log.Printf("[DeferredService] BatchUpdateLastUsed flushed %d accounts", len(updates))
	}
}
