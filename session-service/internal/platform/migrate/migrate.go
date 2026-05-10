package migrate

import (
	"context"
	_ "embed"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schemaSQL string

func Apply(ctx context.Context, pool *pgxpool.Pool) error {
	for _, stmt := range strings.Split(schemaSQL, ";") {
		q := strings.TrimSpace(stmt)
		if q == "" || strings.HasPrefix(q, "--") {
			continue
		}
		if _, err := pool.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
