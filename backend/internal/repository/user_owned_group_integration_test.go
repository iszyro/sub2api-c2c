//go:build ownedgroupintegration

package repository

import (
	"context"
	"database/sql"
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"fmt"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	_ "github.com/Wei-Shaw/sub2api/ent/runtime"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
	"os"
	"testing"
	"time"
)

type userGroupTestEncryptor struct{}

func (userGroupTestEncryptor) Encrypt(v string) (string, error) { return "fixture:" + v, nil }
func (userGroupTestEncryptor) Decrypt(v string) (string, error) {
	if len(v) < 8 {
		return "", fmt.Errorf("invalid fixture")
	}
	return v[8:], nil
}

func TestUserOwnedGroupRepositoryIsolation(t *testing.T) {
	dsn := os.Getenv("GROUP_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("GROUP_TEST_DATABASE_URL is required")
	}
	ctx := context.Background()
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	defer client.Close()
	var owners []int64
	defer func() {
		for _, id := range owners {
			_, _ = db.Exec(`DELETE FROM api_keys WHERE user_id=$1`, id)
			_, _ = db.Exec(`DELETE FROM account_groups WHERE group_id IN(SELECT id FROM groups WHERE owner_user_id=$1) OR account_id IN(SELECT id FROM accounts WHERE owner_user_id=$1)`, id)
			_, _ = db.Exec(`DELETE FROM accounts WHERE owner_user_id=$1`, id)
			_, _ = db.Exec(`DELETE FROM groups WHERE owner_user_id=$1`, id)
			_, _ = db.Exec(`DELETE FROM users WHERE id=$1`, id)
		}
	}()
	suffix := time.Now().UnixNano()
	u1, err := client.User.Create().SetEmail(fmt.Sprintf("group-%d-a@example.test", suffix)).SetPasswordHash("fixture-only").Save(ctx)
	require.NoError(t, err)
	owners = append(owners, u1.ID)
	u2, err := client.User.Create().SetEmail(fmt.Sprintf("group-%d-b@example.test", suffix)).SetPasswordHash("fixture-only").Save(ctx)
	require.NoError(t, err)
	owners = append(owners, u2.ID)
	groups := newGroupRepositoryWithSQL(client, db)
	accounts := newAccountRepositoryWithSQL(client, db, nil)
	accounts.privateEncryptor = userGroupTestEncryptor{}
	resources := service.NewResourceService(accounts, userGroupTestEncryptor{}, &config.Config{Totp: config.TotpConfig{EncryptionKeyConfigured: true}})
	resources.SetGroupRepository(groups)
	resources.VerifyAccount = func(context.Context, *service.Account, string) error { return nil }
	first, err := resources.CreateGroup(ctx, u1.ID, fmt.Sprintf("My OpenAI %d", suffix), "openai")
	require.NoError(t, err)
	second, err := resources.CreateGroup(ctx, u1.ID, "Another OpenAI", "openai")
	require.NoError(t, err)
	foreign, err := resources.CreateGroup(ctx, u2.ID, first.Name, "openai")
	require.NoError(t, err)
	exists, err := groups.ExistsByName(ctx, first.Name)
	require.NoError(t, err)
	require.False(t, exists, "user-owned names must not reserve platform group names")
	a, err := resources.CreateWithInput(ctx, u1.ID, service.ResourceCreateInput{Name: "first account", Platform: "openai", APIKey: "fixture-only", GroupID: &first.ID})
	require.NoError(t, err)
	_, err = resources.CreateWithInput(ctx, u1.ID, service.ResourceCreateInput{Name: "second account", Platform: "openai", APIKey: "fixture-only", GroupID: &first.ID})
	require.NoError(t, err)
	_, err = resources.CreateWithInput(ctx, u2.ID, service.ResourceCreateInput{Name: "foreign account", Platform: "openai", APIKey: "fixture-only", GroupID: &foreign.ID})
	require.NoError(t, err)
	keyRepo := newAPIKeyRepositoryWithSQL(client, db)
	key := &service.APIKey{UserID: u1.ID, Key: fmt.Sprintf("sk-group-fixture-%d", suffix), Name: "group key", GroupID: &first.ID, Status: service.StatusActive}
	require.NoError(t, keyRepo.Create(ctx, key))
	counts, err := groups.GetOwnedGroupCounts(ctx, u1.ID)
	require.NoError(t, err)
	require.EqualValues(t, 2, counts[first.ID].AccountCount)
	require.EqualValues(t, 1, counts[first.ID].KeyCount)
	require.Error(t, resources.DeleteGroup(ctx, u1.ID, first.ID))
	_, err = resources.RenameGroup(ctx, u2.ID, first.ID, "Forbidden")
	require.Error(t, err)
	rate := 1.25
	renamed, err := resources.UpdateGroup(ctx, u1.ID, first.ID, "Renamed own group", &rate)
	require.NoError(t, err)
	require.Equal(t, "Renamed own group", renamed.Name)
	require.Equal(t, rate, renamed.RateMultiplier)
	unused, err := resources.CreateGroup(ctx, u1.ID, "Unused", "openai")
	require.NoError(t, err)
	temporaryKey := &service.APIKey{UserID: u1.ID, Key: fmt.Sprintf("sk-group-temp-%d", suffix), Name: "temporary", GroupID: &unused.ID, Status: service.StatusActive}
	require.NoError(t, keyRepo.Create(ctx, temporaryKey))
	require.Error(t, resources.DeleteGroup(ctx, u1.ID, unused.ID))
	require.NoError(t, keyRepo.Delete(ctx, temporaryKey.ID))
	require.NoError(t, resources.DeleteGroup(ctx, u1.ID, unused.ID))
	rejectedKey := &service.APIKey{UserID: u1.ID, Key: fmt.Sprintf("sk-group-rejected-%d", suffix), Name: "deleted group", GroupID: &unused.ID, Status: service.StatusActive}
	require.Error(t, keyRepo.Create(ctx, rejectedKey))
	changedKey := *key
	changedKey.GroupID = &unused.ID
	require.Error(t, keyRepo.Update(ctx, &changedKey, service.APIKeyUpdateFields{GroupID: true}))
	hydrated, err := keyRepo.GetByKeyForAuth(ctx, key.Key)
	require.NoError(t, err)
	require.Equal(t, &u1.ID, hydrated.Group.OwnerUserID)
	require.Equal(t, rate, hydrated.Group.RateMultiplier)
	keys := &service.APIKeyService{Resources: resources}
	scoped, err := keys.PrepareResourceScope(ctx, hydrated)
	require.NoError(t, err)
	members, owned := service.PrivateResourceCandidates(scoped, []string{"openai"})
	require.True(t, owned)
	require.Len(t, members, 2)
	require.Equal(t, first.ID, *hydrated.GroupID)
	require.Error(t, accounts.BindGroups(ctx, a.ID, []int64{foreign.ID}))
	require.Error(t, groups.BindAccountsToGroup(ctx, foreign.ID, []int64{a.ID}))
	require.NoError(t, resources.AssignGroup(ctx, u1.ID, a.ID, second.ID))
	scoped, err = keys.PrepareResourceScope(ctx, hydrated)
	require.NoError(t, err)
	members, _ = service.PrivateResourceCandidates(scoped, []string{"openai"})
	require.Len(t, members, 1)
	require.NotEqual(t, a.ID, members[0].ID)
	require.Error(t, resources.AssignGroup(ctx, u1.ID, a.ID, foreign.ID))
	listed, err := resources.ListGroups(ctx, u1.ID)
	require.NoError(t, err)
	require.Len(t, listed, 2)
}
