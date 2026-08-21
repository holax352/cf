package report

import (
	"archive/zip"
	"bytes"
	"strings"
)

// zipFile 表示打包进 OOXML 文档的一个部件 (a single part packed into an OOXML document)
type zipFile struct {
	name    string
	content string
}

// buildZip 将若干部件打包为一个 zip 字节流。OOXML 的 docx/pptx 本质上就是 zip。
// (buildZip packs the given parts into a zip byte stream. OOXML docx/pptx are zip archives.)
func buildZip(files []zipFile) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range files {
		w, err := zw.Create(f.name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(f.content)); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// xmlEscape 转义 XML 文本节点中的特殊字符 (Escape special characters for XML text/attribute nodes)
func xmlEscape(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		"\"", "&quot;",
		"'", "&apos;",
	)
	return r.Replace(s)
}
