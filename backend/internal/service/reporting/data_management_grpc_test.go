package reporting_test

import (
	context "context"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	svc_reporting "github.com/Wei-Shaw/sub2api/internal/service/reporting"
	require "github.com/stretchr/testify/require"
	filepath "path/filepath"
	testing "testing"
)

func TestDataManagementService_DeprecatedRPCMethods(t *testing.T) {
	t.Parallel()

	socketPath := filepath.Join(t.TempDir(), "datamanagement.sock")
	svc := svc_reporting.NewDataManagementServiceWithOptions(socketPath, 0)

	_, err := svc.GetConfig(context.Background())
	assertDeprecatedDataManagementError(t, err, socketPath)

	_, err = svc.CreateBackupJob(context.Background(), svc_reporting.DataManagementCreateBackupJobInput{BackupType: "full"})
	assertDeprecatedDataManagementError(t, err, socketPath)

	err = svc.DeleteS3Profile(context.Background(), "s3-default")
	assertDeprecatedDataManagementError(t, err, socketPath)
}

func assertDeprecatedDataManagementError(t *testing.T, err error, socketPath string) {
	t.Helper()

	require.Error(t, err)
	statusCode, status := infraerrors.ToHTTP(err)
	require.Equal(t, 503, statusCode)
	require.Equal(t, svc_reporting.DataManagementDeprecatedReason, status.Reason)
	require.Equal(t, socketPath, status.Metadata["socket_path"])
}
