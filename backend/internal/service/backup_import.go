package service

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/google/uuid"
)

const MaxBackupUploadBytes int64 = 256 << 20
const maxBackupSQLBytes int64 = 8 << 30

type localZIPManifest struct {
	Format         string `json:"format"`
	Version        int    `json:"version"`
	SQLSHA256      string `json:"sql_sha256"`
	KeysInDatabase bool   `json:"keys_in_database"`
}

// Validate and fully materialize SQL before invoking psql: a corrupt ZIP must
// never be discovered only after PostgreSQL has committed a partial input.
func validateLocalZIP(ctx context.Context, source io.ReaderAt, size int64) (sql *os.File, portable bool, err error) {
	return validateLocalZIPWithMode(ctx, source, size, true)
}

func validateLocalZIPWithMode(ctx context.Context, source io.ReaderAt, size int64, materialize bool) (sql *os.File, portable bool, err error) {
	archive, err := zip.NewReader(source, size)
	if err != nil {
		return nil, false, err
	}
	var database, manifest *zip.File
	for _, entry := range archive.File {
		if !entry.Mode().IsRegular() {
			return nil, false, errors.New("backup contains a non-regular file")
		}
		switch entry.Name {
		case "database.sql":
			if database != nil {
				return nil, false, errors.New("duplicate database.sql")
			}
			database = entry
		case "manifest.json":
			if manifest != nil {
				return nil, false, errors.New("duplicate manifest.json")
			}
			manifest = entry
		default:
			return nil, false, fmt.Errorf("unsupported backup entry: %s", entry.Name)
		}
	}
	if database == nil || database.UncompressedSize64 == 0 || database.UncompressedSize64 > uint64(maxBackupSQLBytes) {
		return nil, false, errors.New("backup must contain a non-empty database.sql no larger than 8 GiB")
	}
	var meta localZIPManifest
	if manifest != nil {
		if manifest.UncompressedSize64 > 4096 {
			return nil, false, errors.New("backup manifest is too large")
		}
		reader, openErr := manifest.Open()
		if openErr != nil {
			return nil, false, openErr
		}
		data, readErr := io.ReadAll(io.LimitReader(reader, 4097))
		closeErr := reader.Close()
		if err := errors.Join(readErr, closeErr); err != nil {
			return nil, false, err
		}
		if len(data) > 4096 {
			return nil, false, errors.New("backup manifest is too large")
		}
		if err := json.Unmarshal(data, &meta); err != nil {
			return nil, false, err
		}
		digest, decodeErr := hex.DecodeString(meta.SQLSHA256)
		if meta.Format != "sub2api" || meta.Version != 1 || decodeErr != nil || len(digest) != sha256.Size {
			return nil, false, errors.New("unsupported or invalid backup manifest")
		}
	}
	reader, err := database.Open()
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = reader.Close() }()

	var sink io.Writer = io.Discard
	if materialize {
		sql, err = os.CreateTemp("", "sub2api-restore-*.sql")
		if err != nil {
			return nil, false, err
		}
		defer func() {
			if err != nil {
				_ = sql.Close()
				_ = os.Remove(sql.Name())
			}
		}()
		sink = sql
	}
	digest := sha256.New()
	sqlGuard := newBackupSQLSafetyGuard()
	written, err := io.Copy(io.MultiWriter(sink, digest, sqlGuard), io.LimitReader(&backupContextReader{ctx: ctx, reader: reader}, maxBackupSQLBytes+1))
	if err != nil {
		return sql, false, err
	}
	if err = sqlGuard.Flush(); err != nil {
		return sql, false, err
	}
	if written > maxBackupSQLBytes {
		return sql, false, errors.New("database.sql exceeds 8 GiB")
	}
	if meta.SQLSHA256 != "" && !strings.EqualFold(meta.SQLSHA256, hex.EncodeToString(digest.Sum(nil))) {
		return sql, false, errors.New("database.sql checksum mismatch")
	}
	if sql != nil {
		if _, err = sql.Seek(0, io.SeekStart); err != nil {
			return sql, false, err
		}
	}
	return sql, meta.KeysInDatabase, nil
}

// backupSQLSafetyGuard scans SQL lines outside COPY ... FROM stdin; data blocks
// and rejects psql backslash meta-commands (e.g. \!, \g |, \copy, \i, \o) to
// prevent OS command execution when feeding database.sql to psql.
type backupSQLSafetyGuard struct {
	lineBuf       bytes.Buffer
	inCopyData    bool
	inSingleQuote bool
	inEscapeQuote bool // the open single-quoted string is E'...'
	inDoubleQuote bool
	blockComment  int
	dollarTag     string
}

func newBackupSQLSafetyGuard() *backupSQLSafetyGuard {
	return &backupSQLSafetyGuard{}
}

func (g *backupSQLSafetyGuard) Write(p []byte) (int, error) {
	total := len(p)
	for len(p) > 0 {
		idx := bytes.IndexByte(p, '\n')
		if idx < 0 {
			g.lineBuf.Write(p)
			return total, nil
		}
		g.lineBuf.Write(p[:idx])
		line := g.lineBuf.String()
		g.lineBuf.Reset()
		if err := g.checkLine(line); err != nil {
			return 0, err
		}
		p = p[idx+1:]
	}
	return total, nil
}

func (g *backupSQLSafetyGuard) Flush() error {
	if g.lineBuf.Len() == 0 {
		return nil
	}
	line := g.lineBuf.String()
	g.lineBuf.Reset()
	return g.checkLine(line)
}

func isAllowedPgDumpRestrictLine(trimmed string) bool {
	if !strings.HasPrefix(trimmed, `\restrict `) && !strings.HasPrefix(trimmed, `\unrestrict `) {
		return false
	}
	fields := strings.Fields(trimmed)
	if len(fields) != 2 {
		return false
	}
	token := fields[1]
	if len(token) == 0 || len(token) > 128 {
		return false
	}
	for i := 0; i < len(token); i++ {
		c := token[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-') {
			return false
		}
	}
	return true
}

func (g *backupSQLSafetyGuard) checkLine(raw string) error {
	line := strings.TrimSuffix(raw, "\r")
	if g.inCopyData {
		if line == `\.` {
			g.inCopyData = false
			return nil
		}
		return checkCopyDataLine(line)
	}
	trimmed := strings.TrimSpace(line)
	if !g.inSingleQuote && !g.inDoubleQuote && g.blockComment == 0 && g.dollarTag == "" {
		if strings.HasPrefix(trimmed, `\`) {
			if isAllowedPgDumpRestrictLine(trimmed) {
				return nil
			}
			return errors.New("database.sql contains disallowed psql meta-command")
		}
	}

	// Scan SQL lexical state on this line to detect inline psql meta-commands
	// (e.g. `SELECT 1 \g | id` or `SELECT 1; \! id`) outside quotes/comments.
	inLineComment := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if inLineComment {
			break
		}
		if g.blockComment > 0 {
			if ch == '/' && i+1 < len(line) && line[i+1] == '*' {
				g.blockComment++
				i++
			} else if ch == '*' && i+1 < len(line) && line[i+1] == '/' {
				g.blockComment--
				i++
			}
			continue
		}
		if g.dollarTag != "" {
			if ch == '$' && strings.HasPrefix(line[i:], g.dollarTag) {
				i += len(g.dollarTag) - 1
				g.dollarTag = ""
			}
			continue
		}
		if g.inSingleQuote {
			if ch == '\\' {
				if g.inEscapeQuote {
					i++ // The backslash escapes the next character.
					continue
				}
				// In a plain '...' string a backslash is literal, unless the script
				// turns standard_conforming_strings off. The two readings disagree
				// about where the string ends only for a backslash before a quote,
				// and that disagreement can hide a meta-command, so reject it.
				run := i
				for run < len(line) && line[run] == '\\' {
					run++
				}
				if (run-i)%2 == 1 && run < len(line) && line[run] == '\'' {
					return errors.New("database.sql contains an ambiguous backslash before a quote")
				}
				i = run - 1
				continue
			}
			if ch == '\'' {
				if i+1 < len(line) && line[i+1] == '\'' {
					i++
					continue
				}
				g.inSingleQuote, g.inEscapeQuote = false, false
			}
			continue
		}
		if g.inDoubleQuote {
			if ch == '"' {
				if i+1 < len(line) && line[i+1] == '"' {
					i++
					continue
				}
				g.inDoubleQuote = false
			}
			continue
		}

		// Top-level SQL context
		if ch == '-' && i+1 < len(line) && line[i+1] == '-' {
			inLineComment = true
			break
		}
		if ch == '/' && i+1 < len(line) && line[i+1] == '*' {
			g.blockComment++
			i++
			continue
		}
		if ch == '\'' {
			g.inSingleQuote = true
			g.inEscapeQuote = i > 0 && (line[i-1] == 'e' || line[i-1] == 'E') && (i == 1 || !isSQLIdentifierByte(line[i-2]))
			continue
		}
		if ch == '"' {
			g.inDoubleQuote = true
			continue
		}
		if ch == '$' {
			if tag, ok := parseSQLDollarTag(line[i:]); ok {
				g.dollarTag = tag
				i += len(tag) - 1
				continue
			}
		}
		if ch == '\\' {
			return errors.New("database.sql contains disallowed psql meta-command")
		}
	}

	if !g.inSingleQuote && !g.inDoubleQuote && g.blockComment == 0 && g.dollarTag == "" {
		upper := strings.ToUpper(trimmed)
		if strings.HasPrefix(upper, "COPY ") && strings.HasSuffix(upper, " FROM STDIN;") {
			g.inCopyData = true
		}
	}
	return nil
}

// checkCopyDataLine accepts only the escapes pg_dump writes in COPY data. psql may
// still be reading SQL here (for example when the COPY line continued an open
// statement); no psql command that runs programs or touches files starts with one
// of these characters.
func checkCopyDataLine(line string) error {
	for {
		i := strings.IndexByte(line, '\\')
		if i < 0 {
			return nil
		}
		if i+1 >= len(line) || strings.IndexByte(`bfnrtvN\`, line[i+1]) < 0 {
			return errors.New("database.sql contains an unexpected escape in COPY data")
		}
		line = line[i+2:]
	}
}

func isSQLIdentifierByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '$' || c >= 0x80
}

func parseSQLDollarTag(s string) (string, bool) {
	if len(s) < 2 || s[0] != '$' {
		return "", false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if c == '$' {
			return s[:i+1], true
		}
		if i == 1 {
			if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_') {
				return "", false
			}
		} else if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_') {
			return "", false
		}
	}
	return "", false
}

type backupContextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r *backupContextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(p)
}

// Import only registers a validated backup. Destructive restore still goes
// through the existing administrator-password and operation-lock flow.
func (s *BackupService) ImportLocalZIP(ctx context.Context, upload io.Reader) (_ *BackupRecord, err error) {
	dir := strings.TrimSpace(os.Getenv("DATA_DIR"))
	if dir == "" {
		if info, statErr := os.Stat("/app/data"); statErr == nil && info.IsDir() {
			dir = "/app/data"
		} else {
			dir = "./data"
		}
	}
	dir, err = filepath.Abs(filepath.Join(dir, "backup-imports"))
	if err != nil {
		return nil, err
	}
	root, err := openLocalBackupDirectory(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	id := uuid.NewString()
	name := "sub2api_import_" + id + ".zip"
	file, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = file.Close()
		if err != nil {
			_ = root.Remove(name)
		}
	}()
	size, err := io.Copy(file, io.LimitReader(&backupContextReader{ctx: ctx, reader: upload}, MaxBackupUploadBytes+1))
	if err != nil {
		return nil, err
	}
	if size > MaxBackupUploadBytes {
		return nil, infraerrors.BadRequest("BACKUP_UPLOAD_TOO_LARGE", "backup upload exceeds 256 MiB")
	}
	_, portable, err := validateLocalZIPWithMode(ctx, file, size, false)
	if err != nil {
		return nil, infraerrors.BadRequest("INVALID_BACKUP_ZIP", "invalid backup ZIP: "+err.Error())
	}
	if err := file.Sync(); err != nil {
		return nil, err
	}
	if err := file.Close(); err != nil {
		return nil, err
	}
	now := time.Now()
	record := &BackupRecord{ID: id, Status: "completed", BackupType: "postgres", Storage: "local", LocalDirectory: dir,
		FileName: name, SizeBytes: size, TriggeredBy: "import", Portable: portable,
		StartedAt: now.Format(time.RFC3339), FinishedAt: now.Format(time.RFC3339), ExpiresAt: now.AddDate(0, 0, 7).Format(time.RFC3339)}
	if err := s.saveRecord(ctx, record); err != nil {
		return nil, err
	}
	return record, nil
}
