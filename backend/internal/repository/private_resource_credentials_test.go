package repository

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/DATA-DOG/go-sqlmock"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestPrivateResourceRepositoryEncryptsAndHydratesOAuthDocuments(t *testing.T) {
	crypt, err := NewAESEncryptor(&config.Config{Totp: config.TotpConfig{EncryptionKey: strings.Repeat("ab", 32)}})
	require.NoError(t, err)
	r := &accountRepository{privateEncryptor: crypt}
	owner := int64(7)
	a := &service.Account{ID: 42, OwnerUserID: &owner, Platform: "gemini", Type: "oauth", Status: "active", Schedulable: true, Credentials: map[string]any{"access_token": "secret-access", "refresh_token": "secret-refresh", "project_id": "project"}}
	encoded, err := r.privateAccountForWrite(a)
	require.NoError(t, err)
	body, err := json.Marshal(encoded.Credentials)
	require.NoError(t, err)
	require.NotContains(t, string(body), "secret-access")
	require.NotContains(t, string(body), "secret-refresh")
	require.Equal(t, "encrypted", encoded.Credentials["refresh_token"], "background refresh scans token presence without storing the token")
	decoded := r.decodePrivateAccount(encoded)
	require.Equal(t, "secret-access", decoded.Credentials["access_token"])
	require.Equal(t, "secret-refresh", decoded.Credentials["refresh_token"])
	require.Contains(t, decoded.Credentials, service.PrivateResourceStoredCredentialsKey)
	require.NotContains(t, a.Credentials, service.PrivateResourceCredentialsKey, "do not mutate live provider credentials")
}

func TestPrivateResourceBadCiphertextCannotBeScheduled(t *testing.T) {
	owner := int64(7)
	r := &accountRepository{}
	a := r.decodePrivateAccount(&service.Account{ID: 42, OwnerUserID: &owner, Status: "active", Schedulable: true, Credentials: map[string]any{service.PrivateResourceCredentialsKey: "bad"}})
	require.False(t, a.IsSchedulable())
	require.Empty(t, a.Credentials)
}

func TestPrivateResourceOAuthSessionClaimChecksOwnerAndConsumesOnce(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	r := &accountRepository{sql: db}
	query := `DELETE FROM private_resource_oauth_sessions WHERE id = \$1 AND user_id = \$2 AND expires_at > NOW\(\) RETURNING platform, payload`
	mock.ExpectQuery(query).WithArgs("grant", int64(8)).WillReturnRows(sqlmock.NewRows([]string{"platform", "payload"}))
	_, _, err = r.ClaimResourceOAuthSession(context.Background(), "grant", 8)
	require.ErrorIs(t, err, service.ErrResourceNotFound)
	mock.ExpectQuery(query).WithArgs("grant", int64(7)).WillReturnRows(sqlmock.NewRows([]string{"platform", "payload"}).AddRow("openai", "encrypted-grant"))
	platform, payload, err := r.ClaimResourceOAuthSession(context.Background(), "grant", 7)
	require.NoError(t, err)
	require.Equal(t, "openai", platform)
	require.Equal(t, "encrypted-grant", payload)
	mock.ExpectQuery(query).WithArgs("grant", int64(7)).WillReturnRows(sqlmock.NewRows([]string{"platform", "payload"}))
	_, _, err = r.ClaimResourceOAuthSession(context.Background(), "grant", 7)
	require.ErrorIs(t, err, service.ErrResourceNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPrivateResourceRefreshWriteGuardsRevocationAndOwnership(t *testing.T) {
	var sqlText string
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(captureEntQueryMatcher{actual: &sqlText}))
	require.NoError(t, err)
	defer db.Close()
	crypt, err := NewAESEncryptor(&config.Config{Totp: config.TotpConfig{EncryptionKey: strings.Repeat("ab", 32)}})
	require.NoError(t, err)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	defer client.Close()
	r := &accountRepository{client: client, sql: db, privateEncryptor: crypt}
	mock.ExpectExec("guarded private credential update").WillReturnResult(sqlmock.NewResult(0, 0))
	err = r.updatePrivateCredentials(context.Background(), 42, map[string]any{"access_token": "new-token", service.PrivateResourceStoredCredentialsKey: `{}`})
	require.ErrorIs(t, err, service.ErrResourceUnavailable)
	require.Contains(t, sqlText, `"owner_user_id" IS NOT NULL`)
	require.Contains(t, sqlText, `"deleted_at" IS NULL`)
	require.Contains(t, sqlText, `"status" <>`)
	require.NoError(t, mock.ExpectationsWereMet())
}
