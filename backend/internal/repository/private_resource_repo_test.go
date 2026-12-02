package repository

import (
	"context"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/DATA-DOG/go-sqlmock"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	_ "github.com/Wei-Shaw/sub2api/ent/runtime"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestPrivateResourceExcludedFromEveryPublicPoolQuery(t *testing.T) {
	tests := map[string]func(*accountRepository) error{
		"all": func(r *accountRepository) error { _, e := r.ListSchedulable(context.Background()); return e },
		"platform": func(r *accountRepository) error {
			_, e := r.ListSchedulableByPlatform(context.Background(), "openai")
			return e
		},
		"platforms": func(r *accountRepository) error {
			_, e := r.ListSchedulableByPlatforms(context.Background(), []string{"openai"})
			return e
		},
		"ungrouped": func(r *accountRepository) error {
			_, e := r.ListSchedulableUngroupedByPlatform(context.Background(), "openai")
			return e
		},
		"ungrouped platforms": func(r *accountRepository) error {
			_, e := r.ListSchedulableUngroupedByPlatforms(context.Background(), []string{"openai"})
			return e
		},
		"group": func(r *accountRepository) error {
			_, e := r.ListSchedulableByGroupID(context.Background(), 2)
			return e
		},
		"group platform": func(r *accountRepository) error {
			_, e := r.ListSchedulableByGroupIDAndPlatform(context.Background(), 2, "openai")
			return e
		},
		"group platforms": func(r *accountRepository) error {
			_, e := r.ListSchedulableByGroupIDAndPlatforms(context.Background(), 2, []string{"openai"})
			return e
		},
		"models": func(r *accountRepository) error {
			_, e := r.ListModelAvailabilityCandidates(context.Background(), nil, []string{"openai"}, true)
			return e
		},
	}
	for name, query := range tests {
		t.Run(name, func(t *testing.T) {
			var actual string
			db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(captureEntQueryMatcher{actual: &actual}))
			require.NoError(t, err)
			defer db.Close()
			client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
			defer client.Close()
			r := newAccountRepositoryWithSQL(client, db, nil)
			mock.ExpectQuery("pool query").WillReturnRows(sqlmock.NewRows([]string{"id"}))
			require.NoError(t, query(r))
			require.Contains(t, actual, `"owner_user_id" IS NULL`)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestPrivateResourceBoundPoolNeverFallsBackToPublicDatabase(t *testing.T) {
	owner := int64(7)
	a := &service.Account{ID: 42, OwnerUserID: &owner, Platform: "openai", GroupIDs: []int64{999}, Status: "active", Schedulable: true}
	ctx := service.WithResourceScope(context.Background(), service.ResourceScope{UserID: owner, GroupID: 999, Platform: a.Platform, Accounts: []service.Account{*a}})
	r := &accountRepository{} // Any unintended database access would panic.
	rows, err := r.ListSchedulableByGroupIDAndPlatform(ctx, 999, "openai")
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.EqualValues(t, 42, rows[0].ID)
	rows, err = r.ListSchedulableByPlatform(ctx, "gemini")
	require.NoError(t, err)
	require.Empty(t, rows)
}
