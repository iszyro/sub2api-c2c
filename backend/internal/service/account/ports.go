package account

import "context"

// GroupLookup supplies group binding checks without coupling account management to group CRUD.
// Repositories may additionally implement ExistsByIDs for the existing batch fast path.
type GroupLookup interface {
	GetByID(context.Context, int64) (*Group, error)
}
