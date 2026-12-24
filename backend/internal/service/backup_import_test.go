//go:build unit

package service

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func testBackupZIP(t *testing.T, sql []byte, meta *localZIPManifest, extra string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	entry, err := archive.Create("database.sql")
	require.NoError(t, err)
	_, err = entry.Write(sql)
	require.NoError(t, err)
	if meta != nil {
		entry, err = archive.Create("manifest.json")
		require.NoError(t, err)
		require.NoError(t, json.NewEncoder(entry).Encode(meta))
	}
	if extra != "" {
		_, err = archive.Create(extra)
		require.NoError(t, err)
	}
	require.NoError(t, archive.Close())
	return buffer.Bytes()
}

func TestBackupImportRoundTripWithoutExistingRecords(t *testing.T) {
	t.Setenv("DATA_DIR", t.TempDir())
	source, _, sourceDir := localBackupTestService(t)
	backup, err := source.startLocalBackup(t.Context(), "manual", 0, nil, false)
	require.NoError(t, err)
	data, err := os.ReadFile(filepath.Join(sourceDir, backup.FileName))
	require.NoError(t, err)
	target, dumper, _ := localBackupTestService(t)
	restarts := 0
	target.restartAfterRestore = func() { restarts++ }
	imported, err := target.ImportLocalZIP(t.Context(), bytes.NewReader(data))
	require.NoError(t, err)
	require.True(t, imported.Portable)
	require.Equal(t, "import", imported.TriggeredBy)
	require.Empty(t, dumper.restored, "upload must not restore before password confirmation")
	_, err = target.StartRestore(t.Context(), imported.ID, true)
	require.NoError(t, err)
	target.wg.Wait()
	require.Equal(t, dumper.dumpData, dumper.restored)
	finished, err := target.GetBackupRecord(t.Context(), imported.ID)
	require.NoError(t, err)
	require.Equal(t, "completed", finished.RestoreStatus)
	require.Equal(t, 1, restarts)
}

func TestBackupImportRejectsCorruptionAndUnsafeEntries(t *testing.T) {
	t.Setenv("DATA_DIR", t.TempDir())
	svc, dumper, _ := localBackupTestService(t)
	sql := []byte("SELECT 42;\n")
	sum := sha256.Sum256(sql)
	meta := localZIPManifest{Format: "sub2api", Version: 1, SQLSHA256: hex.EncodeToString(sum[:]), KeysInDatabase: true}
	for _, extra := range []string{"../escape", "/absolute", "database.sql", "manifest.json", "unknown.txt"} {
		_, err := svc.ImportLocalZIP(t.Context(), bytes.NewReader(testBackupZIP(t, sql, &meta, extra)))
		require.Error(t, err)
	}
	meta.SQLSHA256 = strings.Repeat("0", 64)
	_, err := svc.ImportLocalZIP(t.Context(), bytes.NewReader(testBackupZIP(t, sql, &meta, "")))
	require.ErrorContains(t, err, "checksum mismatch")
	_, err = svc.ImportLocalZIP(t.Context(), strings.NewReader("not a ZIP"))
	require.Error(t, err)
	require.Empty(t, dumper.restored)
	files, err := os.ReadDir(filepath.Join(os.Getenv("DATA_DIR"), "backup-imports"))
	require.NoError(t, err)
	require.Empty(t, files, "failed imports must remove their uploaded files")
}

func TestBackupImportLegacyAndCancellation(t *testing.T) {
	t.Setenv("DATA_DIR", t.TempDir())
	svc, _, _ := localBackupTestService(t)
	data := testBackupZIP(t, []byte("SELECT 1;"), nil, "")
	record, err := svc.ImportLocalZIP(t.Context(), bytes.NewReader(data))
	require.NoError(t, err)
	require.False(t, record.Portable)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = svc.ImportLocalZIP(ctx, bytes.NewReader(data))
	require.ErrorIs(t, err, context.Canceled)
}

func TestBackupImportRejectsCRCBeforeRestore(t *testing.T) {
	// Stored data makes it possible to corrupt SQL without damaging the ZIP directory.
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	writer, err := archive.CreateHeader(&zip.FileHeader{Name: "database.sql", Method: zip.Store})
	require.NoError(t, err)
	_, err = io.WriteString(writer, "SELECT corruption_marker;")
	require.NoError(t, err)
	require.NoError(t, archive.Close())
	data := append([]byte(nil), buffer.Bytes()...)
	index := bytes.Index(data, []byte("corruption_marker"))
	require.NotEqual(t, -1, index)
	data[index] = 'x'
	_, _, err = validateLocalZIP(t.Context(), bytes.NewReader(data), int64(len(data)))
	require.Error(t, err)
}

func TestBackupImportTamperingFailsBeforeDatabaseRestore(t *testing.T) {
	t.Setenv("DATA_DIR", t.TempDir())
	svc, dumper, _ := localBackupTestService(t)
	restarts := 0
	svc.restartAfterRestore = func() { restarts++ }
	record, err := svc.ImportLocalZIP(t.Context(), bytes.NewReader(testBackupZIP(t, []byte("SELECT 1;"), nil, "")))
	require.NoError(t, err)
	meta := localZIPManifest{Format: "sub2api", Version: 1, SQLSHA256: strings.Repeat("0", 64), KeysInDatabase: true}
	require.NoError(t, os.WriteFile(filepath.Join(record.LocalDirectory, record.FileName), testBackupZIP(t, []byte("SELECT changed;"), &meta, ""), 0600))
	_, err = svc.StartRestore(t.Context(), record.ID, true)
	require.NoError(t, err)
	svc.wg.Wait()
	record, err = svc.GetBackupRecord(t.Context(), record.ID)
	require.NoError(t, err)
	require.Equal(t, "failed", record.RestoreStatus)
	require.Empty(t, dumper.restored)
	require.Zero(t, restarts)
}

func TestBackupImportRejectsDisallowedPsqlMetaCommands(t *testing.T) {
	t.Setenv("DATA_DIR", t.TempDir())
	svc, _, _ := localBackupTestService(t)

	disallowed := []struct {
		name string
		sql  string
	}{
		{"shell_escape", "\\! id\nSELECT 1;\n"},
		{"inline_shell_escape", "SELECT 1; \\! whoami\n"},
		{"copy_meta", "\\copy users FROM '/etc/passwd'\n"},
		{"include_file", "\\i /tmp/evil.sql\n"},
		{"restrict_with_spaces", "\\restrict abc; \\! id\n"},
	}
	for _, tc := range disallowed {
		t.Run(tc.name, func(t *testing.T) {
			data := testBackupZIP(t, []byte(tc.sql), nil, "")
			_, err := svc.ImportLocalZIP(t.Context(), bytes.NewReader(data))
			require.ErrorContains(t, err, "disallowed psql meta-command")
		})
	}

	t.Run("allows_pg18_restrict_and_copy_data_backslashes", func(t *testing.T) {
		safeSQL := strings.Join([]string{
			"\\restrict AbCd1234xyz",
			"SET statement_timeout = 0;",
			"COPY public.notes (id, body) FROM stdin;",
			"1\t\\\\! literal backslash inside COPY row",
			"2\t\\\\i /not/a/command",
			"\\.",
			"\\unrestrict AbCd1234xyz",
			"",
		}, "\n")
		sum := sha256.Sum256([]byte(safeSQL))
		meta := localZIPManifest{Format: "sub2api", Version: 1, SQLSHA256: hex.EncodeToString(sum[:]), KeysInDatabase: true}
		record, err := svc.ImportLocalZIP(t.Context(), bytes.NewReader(testBackupZIP(t, []byte(safeSQL), &meta, "")))
		require.NoError(t, err)
		require.True(t, record.Portable)
	})
}

func TestBackupSQLGuard(t *testing.T) {
	check := func(sql string) error {
		guard := newBackupSQLSafetyGuard()
		if _, err := guard.Write([]byte(sql)); err != nil {
			return err
		}
		return guard.Flush()
	}
	for name, sql := range map[string]string{
		"pg_dump output": "\\restrict abc123\nSET standard_conforming_strings = on;\n" +
			"COPY public.t (a, b) FROM stdin;\nC:\\\\dir\\tx\\nnext\t\\N\n\\.\n" +
			"ALTER TABLE t ADD CHECK (a ~ '^\\d+\\\\$');\nSELECT E'it\\'s', E'\\\\';\n\\unrestrict abc123\n",
		"function body": "CREATE FUNCTION f() RETURNS text AS $_$ SELECT '\\' $_$ LANGUAGE sql;\n",
	} {
		require.NoError(t, check(sql), name)
	}
	for name, sql := range map[string]string{
		"plain command":                      "\\! id\n",
		"inline command":                     "SELECT 1 \\g | id\n",
		"backslash is literal in '...'":      "SELECT '\\'; \\! id '\n",
		"backslash escapes when turned off":  "SELECT '\\'' \\! id '\n",
		"identifier ending in e is not E''":  "SELECT 1 AS typee'\\'; \\! id '\n",
		"COPY words continue a statement":    "SELECT 1 AS\nCOPY  FROM STDIN;\n\\! id\n",
		"COPY after a semicolon in parens":   "CREATE RULE r AS ON INSERT TO t DO (SELECT 1;\nCOPY t FROM STDIN;\nx \\! id\n",
		"output redirect hidden as COPY row": "COPY t FROM STDIN;\nx\t\\o /tmp/x\n",
	} {
		require.Error(t, check(sql), name)
	}
}
