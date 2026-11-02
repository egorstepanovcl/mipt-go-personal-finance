package ledger

import (
	"net/url"
	"testing"
)

func TestDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://explicit/db")
	if DatabaseURL() != "postgres://explicit/db" {
		t.Fatal("DATABASE_URL must take precedence")
	}
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DB_USER", "user@name")
	t.Setenv("DB_PASS", "p@: /?")
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "55432")
	t.Setenv("DB_NAME", "cashapp")
	u, err := url.Parse(DatabaseURL())
	if err != nil {
		t.Fatal(err)
	}
	password, _ := u.User.Password()
	if u.User.Username() != "user@name" || password != "p@: /?" || u.Host != "localhost:55432" {
		t.Fatalf("DSN escaping failed")
	}
}
