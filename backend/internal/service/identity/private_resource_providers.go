package identity

import (
	bufio "bufio"
	context "context"
	json "encoding/json"
	domain "github.com/Wei-Shaw/sub2api/internal/domain"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	svc_accounttest "github.com/Wei-Shaw/sub2api/internal/service/accounttest"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	urlvalidator "github.com/Wei-Shaw/sub2api/internal/util/urlvalidator"
	gin "github.com/gin-gonic/gin"
	http "net/http"
	url "net/url"
	regexp "regexp"
	sort "sort"
	strings "strings"
	time "time"
)

type ResourcePlatform struct {
	domain.PlatformSpec
	Types       []string `json:"types"`
	Modes       []string `json:"modes"`
	DefaultMode string   `json:"default_mode"`
	OAuth       bool     `json:"oauth"`
}

func ResourcePlatforms() []ResourcePlatform {
	out := make([]ResourcePlatform, 0)
	for _, spec := range domain.Platforms() {
		p := ResourcePlatform{PlatformSpec: spec, Types: []string{svc_contracts.AccountTypeAPIKey}, Modes: []string{}}
		switch spec.ID {
		case svc_contracts.PlatformAnthropic:
			p.Types = append(p.Types, svc_contracts.AccountTypeOAuth, "setup-token", "bedrock", "service_account", "upstream")
			p.OAuth = true
		case svc_contracts.PlatformOpenAI:
			p.Types = append(p.Types, svc_contracts.AccountTypeOAuth, "upstream")
			p.OAuth = true
		case svc_contracts.PlatformGemini:
			p.Types = append(p.Types, svc_contracts.AccountTypeOAuth, "service_account")
			p.OAuth = true
		case svc_contracts.PlatformAntigravity:
			p.Types = []string{svc_contracts.AccountTypeOAuth}
			p.OAuth = true
		case svc_contracts.PlatformGrok:
			p.Types = append(p.Types, svc_contracts.AccountTypeOAuth)
			p.OAuth = true
		}
		if profile := svc_contracts.LookupProviderProfile(spec.ID); profile != nil {
			p.DefaultMode = profile.DefaultMode
			for mode := range profile.Modes {
				p.Modes = append(p.Modes, mode)
			}
			sort.Strings(p.Modes)
		}
		out = append(out, p)
	}
	return out
}

type ResourceCreateInput struct {
	trustedCredentials bool
	GroupID            *int64         `json:"group_id"`
	Name               string         `json:"name" binding:"required,max=100"`
	Platform           string         `json:"platform"`
	Type               string         `json:"type"`
	APIKey             string         `json:"api_key"`
	BaseURL            string         `json:"base_url"`
	AccountMode        string         `json:"account_mode"`
	APIProtocol        string         `json:"api_protocol"`
	TestModel          string         `json:"test_model"`
	Credentials        map[string]any `json:"credentials"`
	AllowedModels      *[]string      `json:"allowed_models"`
	RateMultiplier     *float64       `json:"rate_multiplier"`
}

var resourceCredentialFields = strings.Fields("api_key access_token refresh_token id_token token_type expires_at expires_in scope email email_address org_uuid account_uuid organization_id chatgpt_account_id chatgpt_user_id plan_type client_id oauth_type project_id region location aws_region aws_force_global auth_mode aws_access_key_id aws_secret_access_key aws_session_token service_account_json service_account base_url account_mode api_protocol subscription_tier account_id sub team_id tier_id entitlement_status subscription_expires_at auth_mode auth_type chatgpt_account_is_fedramp")

const resourceAllowedModelsKey = "resource_allowed_models"

// A missing list allows provider defaults; an explicit empty list is invalid.
func (s *ResourceService) NormalizeAllowedModels(models *[]string) (*[]string, error) {
	if models == nil {
		return nil, nil
	}
	if len(*models) == 0 || len(*models) > 200 {
		return nil, svc_contracts.ErrResourceInvalid
	}
	normalized := make([]string, 0, len(*models))
	seen := make(map[string]bool)
	for _, model := range *models {
		model = strings.TrimSpace(model)
		if model == "" || len(model) > 200 || strings.ContainsAny(model, "*\r\n\t ") {
			return nil, svc_contracts.ErrResourceInvalid
		}
		if !seen[model] {
			normalized = append(normalized, model)
			seen[model] = true
		}
	}
	return &normalized, nil
}

func (s *ResourceService) BuildResource(userID int64, in ResourceCreateInput) (*svc_contracts.Account, error) {
	allowedModels, err := s.NormalizeAllowedModels(in.AllowedModels)
	if err != nil {
		return nil, err
	}
	if in.Platform == "" {
		in.Platform = svc_contracts.PlatformOpenAI
	}
	if in.Type == "" {
		in.Type = svc_contracts.AccountTypeAPIKey
	}
	if in.RateMultiplier != nil && *in.RateMultiplier != 1 {
		return nil, svc_contracts.ErrResourceInvalid
	}
	if allowedModels != nil && strings.TrimSpace(in.TestModel) != "" {
		found := false
		for _, model := range *allowedModels {
			if model == strings.TrimSpace(in.TestModel) {
				found = true
				break
			}
		}
		if !found {
			return nil, svc_contracts.ErrResourceInvalid
		}
	}
	if userID <= 0 || strings.TrimSpace(in.Name) == "" || len([]rune(in.Name)) > 100 || len(in.TestModel) > 200 {
		return nil, svc_contracts.ErrResourceInvalid
	}
	var selected *ResourcePlatform
	for _, p := range ResourcePlatforms() {
		if p.ID == in.Platform {
			copy := p
			selected = &copy
			break
		}
	}
	if selected == nil {
		return nil, svc_contracts.ErrResourceInvalid
	}
	validType := false
	for _, t := range selected.Types {
		if t == in.Type {
			validType = true
		}
	}
	if !validType {
		return nil, svc_contracts.ErrResourceInvalid
	}
	credentials := make(map[string]any)
	for key, value := range in.Credentials {
		allowed := false
		for _, field := range resourceCredentialFields {
			if field == key {
				allowed = true
				break
			}
		}
		if !allowed && !in.trustedCredentials {
			return nil, svc_contracts.ErrResourceInvalid
		}
		credentials[key] = value
	}
	if in.APIKey != "" {
		credentials["api_key"] = strings.TrimSpace(in.APIKey)
	}
	if in.BaseURL != "" {
		credentials["base_url"] = strings.TrimSpace(in.BaseURL)
	}
	if in.AccountMode != "" {
		credentials["account_mode"] = in.AccountMode
	}
	if in.APIProtocol != "" {
		credentials["api_protocol"] = in.APIProtocol
	}
	if mode, _ := credentials["account_mode"].(string); mode != "" {
		profile := svc_contracts.LookupProviderProfile(in.Platform)
		if profile == nil {
			return nil, svc_contracts.ErrResourceInvalid
		}
		if _, valid := profile.Modes[mode]; !valid {
			return nil, svc_contracts.ErrResourceInvalid
		}
	}
	if protocol, _ := credentials["api_protocol"].(string); protocol != "" && protocol != svc_contracts.APIProtocolAdaptive && protocol != svc_contracts.APIProtocolChatCompletions && protocol != svc_contracts.APIProtocolAnthropic && protocol != svc_contracts.APIProtocolResponses {
		return nil, svc_contracts.ErrResourceInvalid
	}
	for _, key := range []string{"api_key", "access_token", "refresh_token"} {
		if value, present := credentials[key]; present {
			text, valid := value.(string)
			if !valid || len(text) > 32768 || strings.ContainsAny(text, "\r\n\t ") {
				return nil, svc_contracts.ErrResourceInvalid
			}
		}
	}
	if in.Type == svc_contracts.AccountTypeAPIKey || in.Type == "upstream" {
		if value, _ := credentials["api_key"].(string); value == "" {
			return nil, svc_contracts.ErrResourceInvalid
		}
	}
	if in.Type == svc_contracts.AccountTypeOAuth || in.Type == "setup-token" {
		if value, _ := credentials["access_token"].(string); value == "" {
			return nil, svc_contracts.ErrResourceInvalid
		}
	}
	// User-supplied upstream hosts must be explicitly allowed by the existing
	// platform URL policy. Built-in provider defaults require no user URL.
	if raw, _ := credentials["base_url"].(string); raw != "" && !in.trustedCredentials {
		hosts := []string{"api.openai.com", "api.anthropic.com", "generativelanguage.googleapis.com", "api.x.ai"}
		for _, profile := range ProviderProfiles {
			for _, endpoints := range profile.Modes {
				for _, rawURL := range endpoints.BaseURLs {
					u, _ := url.Parse(rawURL)
					if u != nil {
						hosts = append(hosts, u.Hostname())
					}
				}
			}
		}
		if s.cfg != nil {
			hosts = append(hosts, s.cfg.Security.URLAllowlist.UpstreamHosts...)
		}
		u, err := urlvalidator.ValidateHTTPSURL(raw, urlvalidator.ValidationOptions{AllowedHosts: hosts, RequireAllowlist: true})
		parsed, _ := url.Parse(u)
		if err != nil || parsed == nil || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
			return nil, svc_contracts.ErrResourceInvalid
		}
		credentials["base_url"] = u
	}
	for _, field := range []string{"region", "location", "aws_region"} {
		if region, _ := credentials[field].(string); region != "" && !regexp.MustCompile(`^[a-z0-9-]+$`).MatchString(region) {
			return nil, svc_contracts.ErrResourceInvalid
		}
	}
	if project, _ := credentials["project_id"].(string); project != "" && !regexp.MustCompile(`^[a-zA-Z0-9:._-]+$`).MatchString(project) {
		return nil, svc_contracts.ErrResourceInvalid
	}
	if in.Type == "bedrock" {
		if mode, _ := credentials["auth_mode"].(string); mode == "apikey" {
			if key, _ := credentials["api_key"].(string); key == "" {
				return nil, svc_contracts.ErrResourceInvalid
			}
		} else {
			for _, field := range []string{"aws_access_key_id", "aws_secret_access_key"} {
				if value, _ := credentials[field].(string); value == "" {
					return nil, svc_contracts.ErrResourceInvalid
				}
			}
		}
	}

	if in.Type == svc_contracts.AccountTypeServiceAccount {
		vertex := &svc_contracts.Account{Platform: in.Platform, Type: in.Type, Credentials: credentials}
		if vertex.IsVertexAPIKey() {
			if vertex.GetCredential("api_key") == "" {
				return nil, svc_contracts.ErrResourceInvalid
			}
		} else {
			key, err := svc_contracts.ParseVertexServiceAccountKey(vertex)
			if err != nil || !regexp.MustCompile(`^[a-zA-Z0-9:._-]+$`).MatchString(key.ProjectID) {
				return nil, svc_contracts.ErrResourceInvalid
			}
			// The existing Vertex parser fixes token_uri to Google's endpoint.
			canonical, err := json.Marshal(key)
			if err != nil {
				return nil, svc_contracts.ErrResourceInvalid
			}
			credentials["service_account_json"] = string(canonical)
			delete(credentials, "service_account")
		}
	}

	if allowedModels != nil {
		mapping := make(map[string]any, len(*allowedModels))
		for _, model := range *allowedModels {
			mapping[model] = model
		}
		credentials["model_mapping"] = mapping
	}
	credentials = svc_contracts.SanitizeStoredCredentials(in.Platform, credentials)
	rate := 1.0
	a, err := svc_contracts.BuildAccountForCreate(&svc_contracts.CreateAccountInput{Name: strings.TrimSpace(in.Name), Platform: in.Platform, Type: in.Type, Credentials: credentials, Concurrency: 1, Priority: 50, RateMultiplier: &rate, SkipDefaultGroupBind: true}, map[string]any{})
	if err != nil {
		return nil, svc_contracts.ErrResourceInvalid
	}
	if allowedModels != nil {
		a.Extra[resourceAllowedModelsKey] = *allowedModels
	}
	a.OwnerUserID = &userID
	a.Extra["resource_source"] = "user"
	a.Extra["resource_verified_at"] = time.Now().UTC().Format(time.RFC3339)
	return a, nil
}

func (s *ResourceService) CreateWithInput(ctx context.Context, userID int64, in ResourceCreateInput) (*svc_contracts.Account, error) {
	if !s.credentialStorageReady {
		return nil, infraerrors.New(http.StatusServiceUnavailable, "RESOURCE_ENCRYPTION_NOT_CONFIGURED", "Configure a persistent totp.encryption_key before connecting private resources")
	}
	a, err := s.BuildResource(userID, in)
	if err != nil {
		return nil, err
	}
	if in.GroupID != nil {
		if _, err := s.ownedGroup(ctx, userID, *in.GroupID, a.Platform); err != nil {
			return nil, err
		}
	}
	testModel := strings.TrimSpace(in.TestModel)
	if in.AllowedModels != nil {
		models := a.Extra[resourceAllowedModelsKey].([]string)
		if testModel == "" {
			testModel = models[0]
		}
	}
	if err := s.VerifyResource(ctx, a, testModel); err != nil {
		return nil, err
	}
	encoded, err := EncodePrivateResourceCredentials(s.encryptor, a.Credentials)
	if err != nil {
		return nil, svc_contracts.ErrResourceUnavailable
	}
	a.Credentials = encoded
	group, groupErr := s.resolveGroup(ctx, userID, in.GroupID, a.Platform)
	if groupErr != nil {
		return nil, groupErr
	}
	a.GroupIDs = []int64{group.ID}
	creator, ok := s.accounts.(svc_contracts.AccountDuplicateRepository)
	if !ok {
		return nil, svc_contracts.ErrResourceUnavailable
	}
	if err := creator.CreateWithAccountGroups(ctx, a, []svc_contracts.AccountGroup{{GroupID: group.ID, Priority: a.Priority}}); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *ResourceService) VerifyResource(ctx context.Context, a *svc_contracts.Account, model string) error {
	if s.VerifyAccount != nil {
		return s.VerifyAccount(ctx, a, model)
	}
	// Compatibility seam for old callers/tests. Production installs the shared
	// AccountTestService before registering user routes.
	if a.Platform == svc_contracts.PlatformOpenAI && a.Type == svc_contracts.AccountTypeAPIKey {
		return s.verify(ctx, a.GetCredential("api_key"))
	}
	return svc_contracts.ErrResourceVerification
}

type ResourceProbeWriter struct {
	header http.Header
	body   strings.Builder
}

func (w *ResourceProbeWriter) Header() http.Header { return w.header }

func (w *ResourceProbeWriter) WriteHeader(int) {}

func (w *ResourceProbeWriter) Flush() {}

func (w *ResourceProbeWriter) Write(p []byte) (int, error) {
	n := len(p)
	remaining := (1 << 20) - w.body.Len()
	if remaining > 0 {
		if len(p) > remaining {
			p = p[:remaining]
		}
		_, _ = w.body.Write(p)
	}
	return n, nil
}

func (s *ResourceService) SetAccountTester(tester *svc_accounttest.AccountTestService) {
	s.VerifyAccount = func(ctx context.Context, a *svc_contracts.Account, model string) error {
		ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
		defer cancel()
		writer := &ResourceProbeWriter{header: make(http.Header)}
		c, _ := gin.CreateTestContext(writer)
		c.Request, _ = http.NewRequestWithContext(context.WithValue(ctx, svc_contracts.ResourceProbeContextKey{}, true), http.MethodPost, "/private-resource-probe", nil)
		copy := *a
		// The owner was checked by ResourceService; probe a supplied credential
		// without putting the unpersisted account in any scheduler or group.
		// Preserve private ownership so token providers skip plaintext Redis caches.
		if err := tester.TestProvidedAccountConnection(c, &copy, model, "", "", svc_contracts.AccountTestOptions{}); err != nil {
			return svc_contracts.ErrResourceVerification
		}
		scanner := bufio.NewScanner(strings.NewReader(writer.body.String()))
		scanner.Buffer(make([]byte, 4096), 1<<20)
		for scanner.Scan() {
			line := strings.TrimPrefix(scanner.Text(), "data: ")
			var event svc_contracts.TestEvent
			if json.Unmarshal([]byte(line), &event) == nil && event.Type == "test_complete" && event.Success {
				return nil
			}
		}
		return svc_contracts.ErrResourceVerification
	}
}
