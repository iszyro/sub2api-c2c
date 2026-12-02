package service

import (
	errors "errors"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	collection "github.com/zeromicro/go-zero/core/collection"
	testing "testing"
	time "time"
)

func TestProvideTimingWheelService_ReturnsError(t *testing.T) {
	original := svc_orchestration.NewTimingWheel
	t.Cleanup(func() { svc_orchestration.NewTimingWheel = original })

	svc_orchestration.NewTimingWheel = func(_ time.Duration, _ int, _ collection.Execute) (*collection.TimingWheel, error) {
		return nil, errors.New("boom")
	}

	svc, err := ProvideTimingWheelService()
	if err == nil {
		t.Fatalf("期望返回 error，但得到 nil")
	}
	if svc != nil {
		t.Fatalf("期望返回 nil svc，但得到非空")
	}
}

func TestProvideTimingWheelService_Success(t *testing.T) {
	svc, err := ProvideTimingWheelService()
	if err != nil {
		t.Fatalf("期望 err 为 nil，但得到: %v", err)
	}
	if svc == nil {
		t.Fatalf("期望 svc 非空，但得到 nil")
	}
	svc.Stop()
}
