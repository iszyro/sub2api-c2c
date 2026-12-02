// Compatibility facade for the extracted integrations domain.
package service

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_integrations "github.com/Wei-Shaw/sub2api/internal/service/integrations"
)

const MCPOAuthAccessLifetime = svc_integrations.MCPOAuthAccessLifetime

const MCPOAuthCodeLifetime = svc_integrations.MCPOAuthCodeLifetime

const MCPOAuthGrantLifetime = svc_integrations.MCPOAuthGrantLifetime

const MCPOAuthGrantLimit = svc_integrations.MCPOAuthGrantLimit

const MCPOAuthScope = svc_integrations.MCPOAuthScope

const MCPOAuthTouchInterval = svc_integrations.MCPOAuthTouchInterval

const MCPScopeAdmin = svc_integrations.MCPScopeAdmin

const MCPScopeUser = svc_integrations.MCPScopeUser

const PluginCapabilityOpenAIOAuthOutbound = svc_integrations.PluginCapabilityOpenAIOAuthOutbound

const PluginSignatureTrusted = svc_integrations.PluginSignatureTrusted

const PluginSignatureUnsigned = svc_integrations.PluginSignatureUnsigned

const PluginStateDisabled = svc_integrations.PluginStateDisabled

const PluginStateEnabled = svc_integrations.PluginStateEnabled

const PluginStateError = svc_integrations.PluginStateError

const PluginStateIncompatible = svc_integrations.PluginStateIncompatible

const PluginStateStarting = svc_integrations.PluginStateStarting

func EvaluatePluginCompatibility(manifest svc_integrations.PluginManifest, host svc_integrations.PluginHostInfo) svc_integrations.PluginCompatibility {
	return svc_integrations.EvaluatePluginCompatibility(manifest, host)
}

func NewMCPOAuthService(repo svc_integrations.MCPOAuthRepository, users svc_contracts.UserRepository) *svc_integrations.MCPOAuthService {
	return svc_integrations.NewMCPOAuthService(repo, users)
}

func NewPluginManager(repo svc_integrations.PluginRepository, encryptor svc_contracts.SecretEncryptor, cfg *config.Config, hostInfo svc_integrations.PluginHostInfo, kvStore svc_integrations.PluginKVStore) *svc_integrations.PluginManager {
	return svc_integrations.NewPluginManager(repo, encryptor, cfg, hostInfo, kvStore)
}

func NewPluginPackageInstaller(cfg *config.Config, hostInfo svc_integrations.PluginHostInfo) *svc_integrations.PluginPackageInstaller {
	return svc_integrations.NewPluginPackageInstaller(cfg, hostInfo)
}

type MCPOAuthAuthorizeInput = svc_integrations.MCPOAuthAuthorizeInput

type MCPOAuthClient = svc_integrations.MCPOAuthClient

type MCPOAuthCode = svc_integrations.MCPOAuthCode

type MCPOAuthConsent = svc_integrations.MCPOAuthConsent

type MCPOAuthConsentInput = svc_integrations.MCPOAuthConsentInput

type MCPOAuthCredential = svc_integrations.MCPOAuthCredential

type MCPOAuthError = svc_integrations.MCPOAuthError

type MCPOAuthGrant = svc_integrations.MCPOAuthGrant

type MCPOAuthRegisterInput = svc_integrations.MCPOAuthRegisterInput

type MCPOAuthRepository = svc_integrations.MCPOAuthRepository

type MCPOAuthService = svc_integrations.MCPOAuthService

type MCPOAuthTokenInput = svc_integrations.MCPOAuthTokenInput

type MCPOAuthTokenResponse = svc_integrations.MCPOAuthTokenResponse

type MCPPrincipal = svc_integrations.MCPPrincipal

type PluginAccountDirectory = svc_integrations.PluginAccountDirectory

type PluginBinding = svc_integrations.PluginBinding

type PluginCapability = svc_integrations.PluginCapability

type PluginCompatibility = svc_integrations.PluginCompatibility

type PluginHostInfo = svc_integrations.PluginHostInfo

type PluginInstallation = svc_integrations.PluginInstallation

type PluginKVStore = svc_integrations.PluginKVStore

type PluginManager = svc_integrations.PluginManager

type PluginManifest = svc_integrations.PluginManifest

type PluginPackageInstaller = svc_integrations.PluginPackageInstaller

type PluginRepository = svc_integrations.PluginRepository

type PluginRequirements = svc_integrations.PluginRequirements

type PluginRuntime = svc_integrations.PluginRuntime

type PluginSignature = svc_integrations.PluginSignature

type PluginUIManifest = svc_integrations.PluginUIManifest

var ErrMCPOAuthGrantLimit = svc_integrations.ErrMCPOAuthGrantLimit

var ErrMCPOAuthGrantNotFound = svc_integrations.ErrMCPOAuthGrantNotFound

var ErrMCPOAuthInvalidToken = svc_integrations.ErrMCPOAuthInvalidToken

var ErrMCPOAuthNotFound = svc_integrations.ErrMCPOAuthNotFound

var ErrPluginStateChanged = svc_integrations.ErrPluginStateChanged
