package identity

import (
	context "context"
	json "encoding/json"
	errors "errors"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	io "io"
	http "net/http"
	time "time"

	accountdomain "github.com/Wei-Shaw/sub2api/internal/service/account"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

const PrivateResourceCipherKey = "private_api_key_ciphertext"

func WithResourceScope(ctx context.Context, scope svc_contracts.ResourceScope) context.Context {
	return accountdomain.WithResourceScope(ctx, scope)
}

func PrivateResourceCandidates(ctx context.Context, platforms []string) ([]svc_contracts.Account, bool) {
	return accountdomain.PrivateResourceCandidates(ctx, platforms)
}

func PublicResourceAccounts(accounts []svc_contracts.Account) []svc_contracts.Account {
	return accountdomain.PublicResourceAccounts(accounts)
}

type PrivateResourceRepository interface {
	ListOwnedResources(context.Context, int64) ([]svc_contracts.Account, error)
	UpdateOwnedResourceState(context.Context, int64, int64, string) error
}

type ResourceService struct {
	groupAuthCacheInvalidator svc_contracts.APIKeyAuthCacheInvalidator
	groups                    svc_contracts.GroupRepository
	accounts                  svc_contracts.AccountRepository
	owned                     PrivateResourceRepository
	encryptor                 svc_contracts.SecretEncryptor
	Client                    *http.Client `json:"-" yaml:"-" xml:"-"`
	credentialStorageReady    bool
	cfg                       *config.Config
	VerifyAccount             func(context.Context, *svc_contracts.Account, string) error `json:"-" yaml:"-" xml:"-"`
}

func NewResourceService(accounts svc_contracts.AccountRepository, encryptor svc_contracts.SecretEncryptor, cfg *config.Config) *ResourceService {
	owned, _ := accounts.(PrivateResourceRepository)
	return &ResourceService{cfg: cfg, accounts: accounts, owned: owned, encryptor: encryptor, credentialStorageReady: cfg != nil && cfg.Totp.EncryptionKeyConfigured,
		Client: &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (s *ResourceService) List(ctx context.Context, userID int64) ([]svc_contracts.Account, error) {
	if s.owned == nil {
		return nil, errors.New("resource repository unavailable")
	}
	return s.owned.ListOwnedResources(ctx, userID)
}

func (s *ResourceService) Get(ctx context.Context, userID, id int64) (*svc_contracts.Account, error) {
	a, err := s.accounts.GetByID(ctx, id)
	if err != nil || a == nil || a.OwnerUserID == nil || *a.OwnerUserID != userID {
		return nil, svc_contracts.ErrResourceNotFound
	}
	return a, nil
}

// Phase one deliberately accepts only the official OpenAI endpoint. User input
// cannot choose a host, proxy, protocol, model mapping, or arbitrary credentials.
func (s *ResourceService) verify(ctx context.Context, apiKey string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.openai.com/v1/models", nil)
	if err != nil {
		return svc_contracts.ErrResourceVerification
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	resp, err := s.Client.Do(req)
	if err != nil {
		return svc_contracts.ErrResourceVerification
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return svc_contracts.ErrResourceVerification
	}
	var payload struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&payload); err != nil || len(payload.Data) == 0 {
		return svc_contracts.ErrResourceVerification
	}
	return nil
}

// Create preserves the initial API for existing callers; new clients select
// platform/type through CreateWithInput.
func (s *ResourceService) Create(ctx context.Context, userID int64, name, apiKey string) (*svc_contracts.Account, error) {
	return s.CreateWithInput(ctx, userID, ResourceCreateInput{Name: name, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, APIKey: apiKey})
}

func (s *ResourceService) Verify(ctx context.Context, userID, id int64) error {
	a, err := s.Get(ctx, userID, id)
	if err != nil {
		return err
	}
	credentials, err := s.decryptedCredentials(a)
	if err != nil {
		return err
	}
	copy := *a
	copy.Credentials = credentials
	return s.VerifyResource(ctx, &copy, "")
}

func (s *ResourceService) decryptedCredentials(a *svc_contracts.Account) (map[string]any, error) {
	if _, ok := a.Credentials[PrivateResourceStoredCredentialsKey]; ok {
		return svc_contracts.ShallowCopyMap(a.Credentials), nil
	}
	return DecodePrivateResourceCredentials(s.encryptor, a.Credentials)
}

func (s *ResourceService) SetState(ctx context.Context, userID, id int64, state string) error {
	if state != "active" && state != "paused" && state != "revoked" && state != "deleted" {
		return svc_contracts.ErrResourceInvalid
	}
	if _, err := s.Get(ctx, userID, id); err != nil {
		return err
	}
	if state == "active" {
		if err := s.Verify(ctx, userID, id); err != nil {
			return err
		}
	}
	if s.owned == nil {
		return errors.New("resource repository unavailable")
	}
	return s.owned.UpdateOwnedResourceState(ctx, userID, id, state)
}

// PrepareResourceScope runs after key authentication, including on auth-cache
// hits. Ownership, pause and revocation are always checked against the database.
func (s *APIKeyService) PrepareResourceScope(ctx context.Context, key *svc_contracts.APIKey) (context.Context, error) {
	scope := svc_contracts.ResourceScope{UserID: key.UserID}
	if key.Group != nil && key.Group.OwnerUserID != nil {
		if key.GroupID == nil || *key.Group.OwnerUserID != key.UserID || s.Resources == nil {
			return ctx, svc_contracts.ErrResourceUnavailable
		}
		group, err := s.Resources.ownedGroup(ctx, key.UserID, *key.GroupID, key.Group.Platform)
		if err != nil {
			return ctx, err
		}
		// Retain the real group ID and its persisted pricing, capabilities and model policy.
		key.Group = group
		accounts, err := s.Resources.List(ctx, key.UserID)
		if err != nil {
			return ctx, err
		}
		scope.GroupID, scope.Platform = group.ID, group.Platform
		for _, a := range accounts {
			belongs := false
			for _, id := range a.GroupIDs {
				if id == group.ID {
					belongs = true
					break
				}
			}
			if !belongs || a.OwnerUserID == nil || *a.OwnerUserID != key.UserID || a.Platform != group.Platform {
				continue
			}
			credentials, decodeErr := s.Resources.decryptedCredentials(&a)
			if decodeErr != nil {
				continue
			}
			a.Credentials = credentials
			scope.Accounts = append(scope.Accounts, a)
		}
		ctx = WithResolvedTargetPlatform(ctx, group.Platform)
	}
	return WithResourceScope(ctx, scope), nil
}
