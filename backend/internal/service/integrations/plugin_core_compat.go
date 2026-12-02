package integrations

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	plugincore "github.com/Wei-Shaw/sub2api/internal/service/plugincore"
	pluginv1 "github.com/Wei-Shaw/sub2api/pkg/pluginapi/v1"
	http "net/http"
)

const PluginCapabilityOpenAIOAuthOutbound = plugincore.PluginCapabilityOpenAIOAuthOutbound

const PluginStateDisabled = plugincore.PluginStateDisabled

const PluginStateStarting = plugincore.PluginStateStarting

const PluginStateEnabled = plugincore.PluginStateEnabled

const PluginStateError = plugincore.PluginStateError

const PluginStateIncompatible = plugincore.PluginStateIncompatible

const PluginSignatureTrusted = plugincore.PluginSignatureTrusted

const PluginSignatureUnsigned = plugincore.PluginSignatureUnsigned

var ErrPluginStateChanged = plugincore.ErrPluginStateChanged

type PluginManifest = plugincore.PluginManifest

type PluginRequirements = plugincore.PluginRequirements

type PluginCapability = plugincore.PluginCapability

type PluginRuntime = plugincore.PluginRuntime

type PluginUIManifest = plugincore.PluginUIManifest

type PluginSignature = plugincore.PluginSignature

type PluginCompatibility = plugincore.PluginCompatibility

type PluginInstallation = plugincore.PluginInstallation

type PluginBinding = plugincore.PluginBinding

type PluginRepository = plugincore.PluginRepository

type PluginHostInfo = plugincore.PluginHostInfo

func EvaluatePluginCompatibility(manifest PluginManifest, host PluginHostInfo) PluginCompatibility {
	return plugincore.EvaluatePluginCompatibility(manifest, host)
}

type PluginPackageInstaller = plugincore.PluginPackageInstaller

func NewPluginPackageInstaller(cfg *config.Config, hostInfo PluginHostInfo) *PluginPackageInstaller {
	return plugincore.NewPluginPackageInstaller(cfg, hostInfo)
}

func safePluginJoin(root, relative string) (string, error) {
	return plugincore.SafePluginJoin(root, relative)
}

type PluginKVStore = plugincore.PluginKVStore

type PluginAccountScopeEntry = plugincore.PluginAccountScopeEntry

func NewPluginAccountScope(entries ...PluginAccountScopeEntry) svc_contracts.PluginAccountScope {
	return plugincore.NewPluginAccountScope(entries...)
}

type PluginAccountDirectory = plugincore.PluginAccountDirectory

func NewPluginHostServiceServer(pluginKey string, store PluginKVStore, directory PluginAccountDirectory, scope svc_contracts.PluginAccountScope) *PluginHostServiceServer {
	return plugincore.NewPluginHostServiceServer(pluginKey, store, directory, scope)
}

func headersToPlugin(headers http.Header) map[string]*pluginv1.HeaderValues {
	return plugincore.HeadersToPlugin(headers)
}

func headersFromPlugin(headers map[string]*pluginv1.HeaderValues) http.Header {
	return plugincore.HeadersFromPlugin(headers)
}

type PluginHostServiceServer = plugincore.PluginHostServiceServer
