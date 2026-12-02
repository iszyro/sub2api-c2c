package contracts

import (
	clientidentity "github.com/Wei-Shaw/sub2api/internal/service/clientidentity"
)

func CompareVersions(a, b string) int { return clientidentity.CompareVersions(a, b) }

type ParsedUserID = clientidentity.ParsedUserID

func ParseMetadataUserID(raw string) *ParsedUserID { return clientidentity.ParseMetadataUserID(raw) }

func FormatMetadataUserID(deviceID, accountUUID, sessionID, uaVersion string) string {
	return clientidentity.FormatMetadataUserID(deviceID, accountUUID, sessionID, uaVersion)
}

func ExtractCLIVersion(ua string) string { return clientidentity.ExtractCLIVersion(ua) }
