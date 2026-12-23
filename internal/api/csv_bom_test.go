package api

import (
	"bytes"
	"database/sql"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	dbpkg "github.com/conray/dataseai/internal/db"
)

// 匯出的 CSV 開頭要有 UTF-8 BOM，Excel 才會用 UTF-8 解讀中文。
func TestExport_CSVHasUTF8BOM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.db")
	seed, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer seed.Close()
	if _, err := seed.Exec("CREATE TABLE t (`名稱` TEXT); INSERT INTO t VALUES ('中文測試')"); err != nil {
		t.Fatal(err)
	}
	r, _ := newTestRouterWithSqliteAsMySQLDeps(t, func(d Deps) Deps {
		d.Pool = dbpkg.NewPool(dbpkg.PoolConfig{
			Open: func(driver, dsn string) (*sql.DB, error) { return sql.Open("sqlite3", path) },
		})
		return d
	})
	tok := registerAndLogin(t, r, "alice", "supersecret123")
	connID := seedDMLConn(t, r, tok)
	rec := get(t, r, "/api/db/"+itoa(connID)+"/databases/main/tables/t/export?format=csv", tok)
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d body=%s", rec.Code, rec.Body.String())
	}
	if got, want := rec.Body.String(), "\xEF\xBB\xBF名稱\n中文測試\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

// 匯入時只去掉開頭的 BOM，其餘內容原封不動。
func TestSkipUTF8BOM(t *testing.T) {
	cases := map[string]struct{ in, want string }{
		"有 BOM":   {"\xEF\xBB\xBF名稱\n中文\n", "名稱\n中文\n"},
		"沒有 BOM":  {"名稱\n中文\n", "名稱\n中文\n"},
		"空檔":      {"", ""},
		"不足三個位元組": {"a", "a"},
		"只去掉第一個":  {"\xEF\xBB\xBFa\n\xEF\xBB\xBFb", "a\n\xEF\xBB\xBFb"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := io.ReadAll(skipUTF8BOM(strings.NewReader(c.in)))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, []byte(c.want)) {
				t.Fatalf("got %q, want %q", got, c.want)
			}
		})
	}
}
