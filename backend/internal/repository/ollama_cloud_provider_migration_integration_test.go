//go:build integration

package repository

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	dbmigrations "github.com/Wei-Shaw/sub2api/migrations"
	"github.com/Wei-Shaw/sub2api/pkg/release"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

const ollamaCloudMonitorProviderMigration = "243_ollama_cloud_channel_monitor_provider.sql"

// ollamaCloudProviderMigrationDB 使用独立临时数据库复现生产的旧 provider CHECK。
// 这样测试不会修改共享测试库的约束。
func ollamaProviderMigrationDB(t *testing.T) *sql.DB {
	t.Helper()
	ctx := context.Background()
	name := fmt.Sprintf("validation_ollama_%d", time.Now().UnixNano())
	_, err := integrationDB.ExecContext(ctx, `CREATE DATABASE "`+name+`"`)
	require.NoError(t, err)
	var db *sql.DB
	t.Cleanup(func() {
		if db != nil {
			_ = db.Close()
		}
		_, err := integrationDB.ExecContext(context.Background(), `DROP DATABASE "`+name+`"`)
		require.NoError(t, err)
	})
	uri, err := url.Parse(integrationDSN)
	require.NoError(t, err)
	uri.Path = "/" + name
	db, err = openSQLWithRetry(ctx, uri.String(), 10*time.Second)
	require.NoError(t, err)
	for _, table := range []string{"channel_monitors", "channel_monitor_request_templates"} {
		_, err := db.ExecContext(ctx, `CREATE TABLE `+table+` (
			id BIGSERIAL PRIMARY KEY,
			provider TEXT NOT NULL,
			payload TEXT NOT NULL DEFAULT 'preserved',
			CONSTRAINT `+table+`_provider_check CHECK (provider IN (
				'openai','anthropic','gemini','grok','antigravity',
				'kimi','zhipu','deepseek','minimax','opencode_go'))
		)`)
		require.NoError(t, err)
		_, err = db.ExecContext(ctx, `INSERT INTO `+table+` (provider)
			SELECT unnest(ARRAY['openai','anthropic','gemini','grok','antigravity',
				'kimi','zhipu','deepseek','minimax','opencode_go'])`)
		require.NoError(t, err)
	}
	return db
}

func TestMigrationsOllamaCloudProviderUpgradePreservesDataAndLedger(t *testing.T) {
	ctx := context.Background()
	db := ollamaProviderMigrationDB(t)
	content, err := dbmigrations.FS.ReadFile(ollamaCloudMonitorProviderMigration)
	require.NoError(t, err)
	files := fstest.MapFS{ollamaCloudMonitorProviderMigration: &fstest.MapFile{Data: content}}

	// 检查 migration 持有两个 ACCESS EXCLUSIVE 锁，再回滚这次检查事务。
	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	_, err = tx.ExecContext(ctx, string(content))
	require.NoError(t, err)
	var exclusiveLocks int
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT count(*) FROM pg_locks l
		JOIN pg_class c ON c.oid=l.relation
		WHERE l.pid=pg_backend_pid() AND l.granted AND l.mode='AccessExclusiveLock'
		AND c.relname IN ('channel_monitors','channel_monitor_request_templates')`).Scan(&exclusiveLocks))
	require.Equal(t, 2, exclusiveLocks)
	require.NoError(t, tx.Rollback())

	for _, table := range []string{"channel_monitors", "channel_monitor_request_templates"} {
		var definition string
		require.NoError(t, db.QueryRowContext(ctx, `SELECT pg_get_constraintdef(oid)
			FROM pg_constraint WHERE conrelid=$1::regclass AND conname=$2`, table, table+"_provider_check").Scan(&definition))
		require.NotContains(t, definition, "ollama_cloud")
	}

	require.NoError(t, applyMigrationsFS(ctx, db, files))
	var checksum string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT checksum FROM schema_migrations WHERE filename=$1`, ollamaCloudMonitorProviderMigration).Scan(&checksum))
	require.Equal(t, release.MigrationChecksum(string(content)), checksum)
	for _, table := range []string{"channel_monitors", "channel_monitor_request_templates"} {
		var rows, providers int
		require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*), count(DISTINCT provider)
			FROM `+table+` WHERE payload='preserved'`).Scan(&rows, &providers))
		require.Equal(t, 10, rows)
		require.Equal(t, 10, providers)
		var validated bool
		var constraintID int64
		require.NoError(t, db.QueryRowContext(ctx, `SELECT oid, convalidated FROM pg_constraint
			WHERE conrelid=$1::regclass AND conname=$2`, table, table+"_provider_check").Scan(&constraintID, &validated))
		require.True(t, validated)
		_, err = db.ExecContext(ctx, `INSERT INTO `+table+` (provider) VALUES ('ollama_cloud')`)
		require.NoError(t, err)
		_, err = db.ExecContext(ctx, `INSERT INTO `+table+` (provider) VALUES ('typesafe')`)
		var constraintError *pq.Error
		require.ErrorAs(t, err, &constraintError)
		require.Equal(t, pq.ErrorCode("23514"), constraintError.Code)

		// 不经过 ledger 再次运行 SQL，验证约束已含 ollama_cloud 时不会重建。
		_, err = db.ExecContext(ctx, string(content))
		require.NoError(t, err)
		var repeatedID int64
		require.NoError(t, db.QueryRowContext(ctx, `SELECT oid FROM pg_constraint
			WHERE conrelid=$1::regclass AND conname=$2`, table, table+"_provider_check").Scan(&repeatedID))
		require.Equal(t, constraintID, repeatedID)
	}
	require.NoError(t, applyMigrationsFS(ctx, db, files))
	var ledgerRows int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&ledgerRows))
	require.Equal(t, 1, ledgerRows)
}

func TestMigrationsOllamaCloudProviderFailureRollsBackBothConstraints(t *testing.T) {
	ctx := context.Background()
	db := ollamaProviderMigrationDB(t)
	// 模拟第二张表包含非法 provider，验证两个约束与 ledger 一起回滚。
	_, err := db.ExecContext(ctx, `ALTER TABLE channel_monitor_request_templates
		DROP CONSTRAINT channel_monitor_request_templates_provider_check;
		INSERT INTO channel_monitor_request_templates (provider) VALUES ('unknown_provider')`)
	require.NoError(t, err)
	content, err := dbmigrations.FS.ReadFile(ollamaCloudMonitorProviderMigration)
	require.NoError(t, err)
	err = applyMigrationsFS(ctx, db, fstest.MapFS{ollamaCloudMonitorProviderMigration: &fstest.MapFile{Data: content}})
	require.Error(t, err)
	require.Contains(t, err.Error(), "violated by some row")
	var definition string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT pg_get_constraintdef(oid) FROM pg_constraint
		WHERE conrelid='channel_monitors'::regclass AND conname='channel_monitors_provider_check'`).Scan(&definition))
	require.False(t, strings.Contains(definition, "ollama_cloud"))
	var ledgerRows int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM schema_migrations WHERE filename=$1`, ollamaCloudMonitorProviderMigration).Scan(&ledgerRows))
	require.Zero(t, ledgerRows)
	var preserved int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM channel_monitor_request_templates WHERE provider='unknown_provider'`).Scan(&preserved))
	require.Equal(t, 1, preserved)
}
