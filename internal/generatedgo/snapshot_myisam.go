package generatedgo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// The command gate must stay sealed from enumeration through the filesystem
// cut. FLUSH ENGINE LOGS does not write MyISAM's delayed key blocks.
// In the pinned MySQL 8.4 guest, mi_preload flushes them before reading the
// index (storage/myisam/mi_preload.cc). This preserves READ locks and HANDLER
// positions. Include all persistent MyISAM tables: the global delay_key_write
// setting can also enable delayed writes on tables without a CREATE option.
func flushMyISAMIndexes(ctx context.Context, admin *sql.Conn) error {
	grants, err := readSnapshotGrants(ctx, admin)
	if err != nil {
		return err
	}
	// INFORMATION_SCHEMA silently omits tables the caller cannot see.
	if grants.selectRestricted || !(grants.global["SELECT"] || grants.global["ALL PRIVILEGES"]) {
		return errors.New("snapshot administrator requires unrestricted global SELECT to enumerate MyISAM tables")
	}
	names, err := myISAMTables(ctx, admin)
	if err != nil {
		return err
	}
	for _, name := range names {
		if err := preloadMyISAMIndex(ctx, admin, name); err != nil {
			return fmt.Errorf("load index for %s: %w", name, err)
		}
	}
	return nil
}

func myISAMTables(ctx context.Context, admin *sql.Conn) ([]string, error) {
	// An explicit LIMIT overrides an inherited sql_select_limit. Drain the
	// listing before issuing commands on this same pinned connection.
	rows, err := admin.QueryContext(ctx, `SELECT TABLE_SCHEMA, TABLE_NAME
 FROM information_schema.TABLES
 WHERE ENGINE='MyISAM' AND TABLE_TYPE='BASE TABLE'
 LIMIT 18446744073709551615`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	quote := func(id string) string { return "`" + strings.ReplaceAll(id, "`", "``") + "`" }
	var names []string
	for rows.Next() {
		var schema, table string
		if err := rows.Scan(&schema, &table); err != nil {
			return nil, err
		}
		names = append(names, quote(schema)+"."+quote(table))
	}
	return names, rows.Err()
}

func preloadMyISAMIndex(ctx context.Context, admin *sql.Conn, name string) error {
	rows, err := admin.QueryContext(ctx, "LOAD INDEX INTO CACHE "+name)
	if err != nil {
		return err
	}
	defer rows.Close()
	// MySQL reports admin statement errors in result rows even when Query
	// succeeds. Expect one success row for this single qualified table.
	ok := false
	for rows.Next() {
		var table, op, kind, msg string
		if err := rows.Scan(&table, &op, &kind, &msg); err != nil {
			return err
		}
		if ok || op != "preload_keys" || kind != "status" || msg != "OK" {
			return fmt.Errorf("unexpected %s result: %s: %s", op, kind, msg)
		}
		ok = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if !ok {
		return errors.New("missing index preload status")
	}
	return nil
}
