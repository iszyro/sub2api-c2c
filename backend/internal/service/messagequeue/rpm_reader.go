package messagequeue

import "context"

// RPMReader is the queue's read-only view of the RPM counter.
// Incrementing and batch queries remain owned by the gateway.
type RPMReader interface {
	GetRPM(ctx context.Context, accountID int64) (int, error)
}
