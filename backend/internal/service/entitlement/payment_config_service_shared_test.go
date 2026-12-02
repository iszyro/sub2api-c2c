package entitlement_test

import (
	sql "database/sql"
	dialect "entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	fmt "fmt"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	enttest "github.com/Wei-Shaw/sub2api/ent/enttest"
	_ "modernc.org/sqlite"
	strings "strings"
	testing "testing"
)

func newPaymentConfigServiceTestClient(t *testing.T) *dbent.Client {
	t.Helper()

	dbName := fmt.Sprintf(
		"file:%s?mode=memory&cache=shared",
		strings.NewReplacer("/", "_", " ", "_").Replace(t.Name()),
	)
	db, err := sql.Open("sqlite", dbName)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		t.Fatalf("enable foreign keys: %v", err)
	}

	drv := entsql.OpenDB(dialect.SQLite, db)
	client := enttest.NewClient(t, enttest.WithOptions(dbent.Driver(drv)))
	t.Cleanup(func() { _ = client.Close() })
	return client
}
