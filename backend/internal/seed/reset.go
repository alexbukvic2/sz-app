package seed

import (
	"context"
	"fmt"
	"strings"

	"firebase.google.com/go/v4/auth"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/api/iterator"
)

// gooseTable keeps the migration state, so a reset never touches the schema.
const gooseTable = "goose_db_version"

// ResetAuth deletes every account in the Firebase Auth Emulator.
func ResetAuth(ctx context.Context, client *auth.Client) error {
	var uids []string
	it := client.Users(ctx, "")
	for {
		u, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return fmt.Errorf("list accounts: %w", err)
		}
		uids = append(uids, u.UID)
	}
	// DeleteUsers takes at most 1000 UIDs per call.
	for start := 0; start < len(uids); start += 1000 {
		batch := uids[start:min(start+1000, len(uids))]
		res, err := client.DeleteUsers(ctx, batch)
		if err != nil {
			return fmt.Errorf("delete accounts: %w", err)
		}
		if res.FailureCount > 0 {
			return fmt.Errorf("delete accounts: %d failed: %v", res.FailureCount, res.Errors[0].Reason)
		}
	}
	return nil
}

// ResetDatabase empties every table except goose's version table. The schema
// stays as the migrations left it.
func ResetDatabase(ctx context.Context, pool *pgxpool.Pool) error {
	rows, err := pool.Query(ctx, `
		SELECT format('%I.%I', schemaname, tablename)
		FROM pg_tables
		WHERE schemaname NOT IN ('pg_catalog', 'information_schema')
		  AND tablename <> $1`, gooseTable)
	if err != nil {
		return fmt.Errorf("list tables: %w", err)
	}
	var tables []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			rows.Close()
			return fmt.Errorf("list tables: %w", err)
		}
		tables = append(tables, t)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list tables: %w", err)
	}
	if len(tables) == 0 {
		return nil
	}
	if _, err := pool.Exec(ctx, "TRUNCATE "+strings.Join(tables, ", ")+" RESTART IDENTITY CASCADE"); err != nil {
		return fmt.Errorf("truncate tables: %w", err)
	}
	return nil
}
