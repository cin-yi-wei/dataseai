package api

import (
	"bufio"
	"io"
)

// utf8BOM 讓 Excel 以 UTF-8 開啟 CSV；沒有它時會用系統編碼（例如 Big5），中文變亂碼。
const utf8BOM = "\xEF\xBB\xBF"

// skipUTF8BOM 去掉開頭的 BOM，避免它被當成第一個欄位名稱的一部分。
func skipUTF8BOM(r io.Reader) io.Reader {
	br := bufio.NewReader(r)
	if head, _ := br.Peek(len(utf8BOM)); string(head) == utf8BOM {
		_, _ = br.Discard(len(utf8BOM))
	}
	return br
}
