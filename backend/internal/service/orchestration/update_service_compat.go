package orchestration

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	updater "github.com/Wei-Shaw/sub2api/internal/service/updater"
)

var ErrNoUpdateAvailable = updater.ErrNoUpdateAvailable

var ErrRollbackVersionNotAllowed = updater.ErrRollbackVersionNotAllowed

type UpdateCache = updater.UpdateCache

type UpdateService = updater.UpdateService

func NewUpdateService(cache UpdateCache, githubClient svc_contracts.GitHubReleaseClient, version, buildType string) *UpdateService {
	return updater.NewUpdateService(cache, githubClient, version, buildType)
}

type UpdateInfo = updater.UpdateInfo

type ReleaseInfo = updater.ReleaseInfo

type Asset = updater.Asset

type RollbackVersion = updater.RollbackVersion

type GitHubAsset = updater.GitHubAsset
