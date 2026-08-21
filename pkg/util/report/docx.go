package report

import (
	"fmt"
	"strings"
)

// docxContentTypes 是 [Content_Types].xml 内容 ([Content_Types].xml body)
const docxContentTypes = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
</Types>`

// docxRootRels 是 _rels/.rels 内容 (_rels/.rels body)
const docxRootRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`

// docxHeading 生成一个标题段落 (Build a heading paragraph)
func docxHeading(text string, size int, color string) string {
	return fmt.Sprintf(
		`<w:p><w:pPr><w:spacing w:before="240" w:after="120"/></w:pPr><w:r><w:rPr><w:b/><w:color w:val="%s"/><w:sz w:val="%d"/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r></w:p>`,
		color, size, xmlEscape(text))
}

// docxParagraph 生成一个普通段落 (Build a normal paragraph)
func docxParagraph(text, color string, size int) string {
	return fmt.Sprintf(
		`<w:p><w:r><w:rPr><w:color w:val="%s"/><w:sz w:val="%d"/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r></w:p>`,
		color, size, xmlEscape(text))
}

// docxCell 生成一个表格单元格 (Build a table cell)
func docxCell(text string, header bool) string {
	rPr := `<w:sz w:val="18"/>`
	tcPr := ""
	if header {
		rPr = `<w:b/><w:color w:val="FFFFFF"/><w:sz w:val="18"/>`
		tcPr = `<w:tcPr><w:shd w:val="clear" w:color="auto" w:fill="0F172A"/></w:tcPr>`
	}
	return fmt.Sprintf(
		`<w:tc>%s<w:p><w:pPr><w:rPr>%s</w:rPr></w:pPr><w:r><w:rPr>%s</w:rPr><w:t xml:space="preserve">%s</w:t></w:r></w:p></w:tc>`,
		tcPr, rPr, rPr, xmlEscape(text))
}

// docxRow 生成一个表格行 (Build a table row)
func docxRow(cells []string, header bool) string {
	var b strings.Builder
	b.WriteString("<w:tr>")
	for _, c := range cells {
		b.WriteString(docxCell(c, header))
	}
	b.WriteString("</w:tr>")
	return b.String()
}

// docxTable 生成一个带边框的表格 (Build a bordered table)
func docxTable(header []string, rows [][]string) string {
	var b strings.Builder
	b.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="5000" w:type="pct"/>`)
	b.WriteString(`<w:tblBorders>`)
	for _, e := range []string{"top", "left", "bottom", "right", "insideH", "insideV"} {
		b.WriteString(fmt.Sprintf(`<w:%s w:val="single" w:sz="4" w:space="0" w:color="D0D5DD"/>`, e))
	}
	b.WriteString(`</w:tblBorders><w:tblLook w:val="04A0" w:firstRow="1" w:lastRow="0" w:firstColumn="0" w:lastColumn="0" w:noHBand="0" w:noVBand="1"/></w:tblPr>`)
	b.WriteString("<w:tblGrid>")
	for range header {
		b.WriteString("<w:gridCol/>")
	}
	b.WriteString("</w:tblGrid>")
	b.WriteString(docxRow(header, true))
	for _, r := range rows {
		b.WriteString(docxRow(r, false))
	}
	b.WriteString("</w:tbl>")
	// 表格后追加一个空段落，避免表格紧贴 (empty paragraph after table so Word keeps spacing)
	b.WriteString(`<w:p/>`)
	return b.String()
}

// RenderDOCX 将汇总数据渲染成 Word 文档 (.docx) 字节流。
// (RenderDOCX renders the aggregated data into a Word document (.docx) byte stream.)
func RenderDOCX(d Data) ([]byte, error) {
	var body strings.Builder

	// 封面标题与元信息 (Cover title and metadata)
	body.WriteString(docxHeading(d.Title, 56, "0F172A"))
	body.WriteString(docxParagraph(
		fmt.Sprintf("生成时间 (Generated at): %s    |    CF 版本 (Version): %s", d.GeneratedAt, d.ToolVersion),
		"5B6577", 18))

	// 概览 (Overview)
	body.WriteString(docxHeading("概览 (Overview)", 32, "2F6FED"))
	body.WriteString(docxTable([]string{"资源类型 (Resource)", "数量 (Count)"}, d.Summary))

	// 各章节 (Sections)
	for i, s := range d.Sections {
		body.WriteString(docxHeading(fmt.Sprintf("%d. %s（%d）", i+1, s.Title, s.Count()), 28, "2F6FED"))
		if s.Count() == 0 {
			body.WriteString(docxParagraph("暂无数据 (No data collected)", "5B6577", 18))
			continue
		}
		body.WriteString(docxTable(s.Header, s.Rows))
	}

	document := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` +
		body.String() +
		`<w:sectPr><w:pgSz w:w="15840" w:h="12240" w:orient="landscape"/><w:pgMar w:top="720" w:right="720" w:bottom="720" w:left="720" w:header="0" w:footer="0" w:gutter="0"/></w:sectPr>` +
		`</w:body></w:document>`

	files := []zipFile{
		{name: "[Content_Types].xml", content: docxContentTypes},
		{name: "_rels/.rels", content: docxRootRels},
		{name: "word/document.xml", content: document},
	}
	return buildZip(files)
}
