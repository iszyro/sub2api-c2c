//go:build unit

package accountusage_test

import (
	context "context"
	json "encoding/json"
	errors "errors"
	reflect "reflect"
	sync "sync"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

var errGrokCatalogMemoryInvalidJSON = errors.New("grok model catalog: invalid json")

// grokCatalogMemoryRepo is the thread-safe account fixture shared with later catalog persistence tests.
type grokCatalogMemoryRepo struct {
	svc_contracts.AccountRepository
	mu                        sync.Mutex
	account                   *svc_contracts.Account
	deleted                   bool
	getCalls                  int
	casCalls                  int
	updateExtraCalls          int
	conflictsRemaining        int
	writesWithoutContextCheck bool
	onConflict                func(*svc_contracts.Account)
	afterCAS                  func()
}

func newGrokCatalogMemoryRepo(account *svc_contracts.Account) *grokCatalogMemoryRepo {
	return &grokCatalogMemoryRepo{account: cloneGrokCatalogMemoryAccount(account)}
}

func (r *grokCatalogMemoryRepo) GetByID(ctx context.Context, id int64) (*svc_contracts.Account, error) {
	if !r.writesWithoutContextCheck {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.getCalls++
	if r.deleted || r.account == nil || r.account.ID != id {
		return nil, svc_contracts.ErrAccountNotFound
	}
	return cloneGrokCatalogMemoryAccount(r.account), nil
}

func (r *grokCatalogMemoryRepo) UpdateExtra(ctx context.Context, id int64, updates map[string]any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.updateExtraCalls++
	if r.deleted || r.account == nil || r.account.ID != id {
		return svc_contracts.ErrAccountNotFound
	}
	if r.account.Extra == nil {
		r.account.Extra = map[string]any{}
	}
	for key, value := range updates {
		r.account.Extra[key] = cloneGrokCatalogMemoryValue(value)
	}
	return nil
}

func (r *grokCatalogMemoryRepo) CompareAndSwapGrokObservedModels(ctx context.Context, id int64, expected, next json.RawMessage) (bool, error) {
	if !r.writesWithoutContextCheck {
		if err := ctx.Err(); err != nil {
			return false, err
		}
	}
	expectedJSON, err := normalizeGrokCatalogMemoryJSON(expected)
	if err != nil {
		return false, err
	}
	nextJSON, err := normalizeGrokCatalogMemoryJSON(next)
	if err != nil {
		return false, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.casCalls++
	if r.conflictsRemaining > 0 {
		r.conflictsRemaining--
		if r.onConflict != nil {
			r.onConflict(r.account)
		}
		if r.afterCAS != nil {
			r.afterCAS()
		}
		return false, nil
	}
	if r.deleted || r.account == nil || r.account.ID != id || r.account.Platform != svc_contracts.PlatformGrok {
		if r.afterCAS != nil {
			r.afterCAS()
		}
		return false, nil
	}
	current, err := grokCatalogMemoryCurrentJSON(r.account)
	if err != nil {
		return false, err
	}
	if !grokCatalogMemoryJSONEqual(current, expectedJSON) {
		if r.afterCAS != nil {
			r.afterCAS()
		}
		return false, nil
	}
	var decoded any
	if err := json.Unmarshal(nextJSON, &decoded); err != nil {
		return false, err
	}
	if r.account.Extra == nil {
		r.account.Extra = map[string]any{}
	}
	r.account.Extra[svc_contracts.GrokObservedModelsExtraKey] = cloneGrokCatalogMemoryValue(decoded)
	if r.afterCAS != nil {
		r.afterCAS()
	}
	return true, nil
}

func grokCatalogMemoryCurrentJSON(account *svc_contracts.Account) (json.RawMessage, error) {
	var current any
	if account != nil && account.Extra != nil {
		current = account.Extra[svc_contracts.GrokObservedModelsExtraKey]
	}
	raw, err := json.Marshal(current)
	if err != nil {
		return nil, err
	}
	return raw, nil
}

func normalizeGrokCatalogMemoryJSON(raw json.RawMessage) (json.RawMessage, error) {
	if len(bytesTrimSpace(raw)) == 0 {
		return json.RawMessage("null"), nil
	}
	if !json.Valid(raw) {
		return nil, errGrokCatalogMemoryInvalidJSON
	}
	return raw, nil
}

func grokCatalogMemoryJSONEqual(left, right json.RawMessage) bool {
	var lhs, rhs any
	if err := json.Unmarshal(left, &lhs); err != nil {
		return false
	}
	if err := json.Unmarshal(right, &rhs); err != nil {
		return false
	}
	return reflect.DeepEqual(lhs, rhs)
}

func cloneGrokCatalogMemoryAccount(account *svc_contracts.Account) *svc_contracts.Account {
	if account == nil {
		return nil
	}
	cloned := *account
	cloned.Extra = cloneGrokCatalogMemoryMap(account.Extra)
	cloned.Credentials = cloneGrokCatalogMemoryMap(account.Credentials)
	if account.GroupIDs != nil {
		cloned.GroupIDs = append([]int64(nil), account.GroupIDs...)
	}
	if account.RateMultiplier != nil {
		value := *account.RateMultiplier
		cloned.RateMultiplier = &value
	}
	return &cloned
}

func cloneGrokCatalogMemoryMap(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	cloned, ok := cloneGrokCatalogMemoryValue(in).(map[string]any)
	if !ok {
		return map[string]any{}
	}
	return cloned
}

func cloneGrokCatalogMemoryValue(value any) any {
	raw, err := json.Marshal(value)
	if err != nil {
		panic("grok catalog memory value must be json: " + err.Error())
	}
	var cloned any
	if err := json.Unmarshal(raw, &cloned); err != nil {
		panic("grok catalog memory value must be json: " + err.Error())
	}
	return cloned
}

func bytesTrimSpace(raw []byte) []byte {
	start, end := 0, len(raw)
	for start < end && isASCIISpace(raw[start]) {
		start++
	}
	for end > start && isASCIISpace(raw[end-1]) {
		end--
	}
	return raw[start:end]
}

func isASCIISpace(b byte) bool {
	return b == ' ' || b == '\n' || b == '\t' || b == '\r'
}
