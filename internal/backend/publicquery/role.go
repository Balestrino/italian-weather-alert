package publicquery

import (
	"context"
	_ "embed"
	"errors"
	"regexp"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed role.sql
var publicGrants string

// ProvisionReader runs after all schema migrations, including after a no-ACL
// restore. Bind the password separately so it never appears in the SQL text.
func ProvisionReader(ctx context.Context, pool *pgxpool.Pool, password string) error {
	if !regexp.MustCompile("^[0-9a-f]{64}$").MatchString(password) || password == pool.Config().ConnConfig.Password {
		return errors.New("invalid or reused public database credential")
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, "SELECT set_config('iwa.reader_password', $1, true)", password); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, publicGrants); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
