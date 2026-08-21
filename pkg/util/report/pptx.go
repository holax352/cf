package report

import (
	"fmt"
	"strings"
)

// 幻灯片尺寸 (16:9)，单位 EMU (slide size in EMU, 16:9)
const (
	slideCX = 12192000
	slideCY = 6858000
	// maxRowsPerSlide 单张幻灯片表格最多的数据行数，超出则分页。
	// (max data rows per slide table; more than this paginates to a new slide.)
	maxRowsPerSlide = 10
)

// pptxTextBox 生成一个文本框形状，text 中的每个元素为一行。
// (Build a text box shape; each element of text is one line.)
func pptxTextBox(id int, name string, x, y, cx, cy int, lines []string, sz int, color string, bold bool) string {
	b := ""
	if bold {
		b = ` b="1"`
	}
	var paras strings.Builder
	for _, ln := range lines {
		paras.WriteString(fmt.Sprintf(
			`<a:p><a:r><a:rPr lang="zh-CN" sz="%d"%s dirty="0"><a:solidFill><a:srgbClr val="%s"/></a:solidFill></a:rPr><a:t>%s</a:t></a:r></a:p>`,
			sz, b, color, xmlEscape(ln)))
	}
	if paras.Len() == 0 {
		paras.WriteString(`<a:p><a:endParaRPr lang="zh-CN"/></a:p>`)
	}
	return fmt.Sprintf(
		`<p:sp><p:nvSpPr><p:cNvPr id="%d" name="%s"/><p:cNvSpPr txBox="1"/><p:nvPr/></p:nvSpPr>`+
			`<p:spPr><a:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm>`+
			`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom><a:noFill/></p:spPr>`+
			`<p:txBody><a:bodyPr wrap="square" rtlCol="0"><a:normAutofit/></a:bodyPr><a:lstStyle/>%s</p:txBody></p:sp>`,
		id, name, x, y, cx, cy, paras.String())
}

// pptxTitle 生成使用母片标题占位符的标题形状 (Build a title shape bound to the master's title placeholder)
func pptxTitle(id int, text string) string {
	return fmt.Sprintf(
		`<p:sp><p:nvSpPr><p:cNvPr id="%d" name="Title"/><p:cNvSpPr><a:spLocks noGrp="1"/></p:cNvSpPr><p:nvPr><p:ph type="title"/></p:nvPr></p:nvSpPr>`+
			`<p:spPr/><p:txBody><a:bodyPr/><a:lstStyle/><a:p><a:r><a:rPr lang="zh-CN" dirty="0"/><a:t>%s</a:t></a:r></a:p></p:txBody></p:sp>`,
		id, xmlEscape(text))
}

// pptxTableCell 生成一个表格单元格 (Build a table cell)
func pptxTableCell(text string, header bool) string {
	sz := 900
	color := "1A2233"
	bold := ""
	fill := `<a:solidFill><a:srgbClr val="FFFFFF"/></a:solidFill>`
	if header {
		sz = 1000
		color = "FFFFFF"
		bold = ` b="1"`
		fill = `<a:solidFill><a:srgbClr val="0F172A"/></a:solidFill>`
	}
	return fmt.Sprintf(
		`<a:tc><a:txBody><a:bodyPr/><a:lstStyle/><a:p><a:r><a:rPr lang="zh-CN" sz="%d"%s dirty="0"><a:solidFill><a:srgbClr val="%s"/></a:solidFill></a:rPr><a:t>%s</a:t></a:r></a:p></a:txBody>`+
			`<a:tcPr marL="45720" marR="45720" marT="22860" marB="22860" anchor="ctr">%s</a:tcPr></a:tc>`,
		sz, bold, color, xmlEscape(text), fill)
}

// pptxTableRow 生成一个表格行 (Build a table row)
func pptxTableRow(h int, cells []string, header bool) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<a:tr h="%d">`, h))
	for _, c := range cells {
		b.WriteString(pptxTableCell(c, header))
	}
	b.WriteString(`</a:tr>`)
	return b.String()
}

// pptxTable 生成一个表格图形框 (Build a table graphicFrame)
func pptxTable(id int, x, y, cx int, header []string, rows [][]string) string {
	cols := len(header)
	if cols == 0 {
		cols = 1
	}
	colW := cx / cols
	rowH := 320000

	var grid strings.Builder
	for i := 0; i < cols; i++ {
		w := colW
		if i == cols-1 {
			w = cx - colW*(cols-1) // 最后一列吸收余数 (last column absorbs the remainder)
		}
		grid.WriteString(fmt.Sprintf(`<a:gridCol w="%d"/>`, w))
	}

	var trs strings.Builder
	trs.WriteString(pptxTableRow(rowH, header, true))
	for _, r := range rows {
		trs.WriteString(pptxTableRow(rowH, r, false))
	}

	return fmt.Sprintf(
		`<p:graphicFrame><p:nvGraphicFramePr><p:cNvPr id="%d" name="Table"/><p:cNvGraphicFramePr><a:graphicFrameLocks noGrp="1"/></p:cNvGraphicFramePr><p:nvPr/></p:nvGraphicFramePr>`+
			`<p:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></p:xfrm>`+
			`<a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/table">`+
			`<a:tbl><a:tblPr firstRow="1" bandRow="1"><a:tableStyleId>{5940675A-B579-460E-94D1-54222C63F5DA}</a:tableStyleId></a:tblPr>`+
			`<a:tblGrid>%s</a:tblGrid>%s</a:tbl></a:graphicData></a:graphic></p:graphicFrame>`,
		id, x, y, cx, rowH*(len(rows)+1), grid.String(), trs.String())
}

// slideWrap 把若干形状包成一张完整的幻灯片 XML (Wrap shapes into a full slide XML)
func slideWrap(shapes string) string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<p:sld xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main">
<p:cSld><p:spTree>
<p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr>
<p:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/><a:chOff x="0" y="0"/><a:chExt cx="0" cy="0"/></a:xfrm></p:grpSpPr>` +
		shapes +
		`</p:spTree></p:cSld><p:clrMapOvr><a:overrideClrMapping bg1="lt1" tx1="dk1" bg2="lt2" tx2="dk2" accent1="accent1" accent2="accent2" accent3="accent3" accent4="accent4" accent5="accent5" accent6="accent6" hlink="hlink" folHlink="folHlink"/></p:clrMapOvr></p:sld>`
}

// buildSlides 根据汇总数据生成所有幻灯片的 XML，返回每张幻灯片的内容。
// (Build the XML for all slides from the aggregated data.)
func buildSlides(d Data) []string {
	var slides []string

	// 封面 (Cover slide)
	cover := pptxTitle(2, d.Title)
	metaLines := []string{
		fmt.Sprintf("生成时间 (Generated at): %s", d.GeneratedAt),
		fmt.Sprintf("CF 版本 (Version): %s", d.ToolVersion),
		"",
		"资源概览 (Overview):",
	}
	for _, row := range d.Summary {
		metaLines = append(metaLines, fmt.Sprintf("· %s：%s", row[0], row[1]))
	}
	cover += pptxTextBox(3, "Cover Meta", 457200, 1600200, 11277600, 4800000, metaLines, 1600, "5B6577", false)
	slides = append(slides, slideWrap(cover))

	// 各章节 (Section slides, paginated)
	for _, s := range d.Sections {
		if s.Count() == 0 {
			shapes := pptxTitle(2, s.Title) +
				pptxTextBox(3, "Empty", 457200, 1600200, 11277600, 1000000,
					[]string{"暂无数据 (No data collected)"}, 1600, "5B6577", false)
			slides = append(slides, slideWrap(shapes))
			continue
		}
		// 分页 (paginate rows)
		total := s.Count()
		pages := (total + maxRowsPerSlide - 1) / maxRowsPerSlide
		for p := 0; p < pages; p++ {
			start := p * maxRowsPerSlide
			end := start + maxRowsPerSlide
			if end > total {
				end = total
			}
			title := s.Title
			if pages > 1 {
				title = fmt.Sprintf("%s（%d/%d）", s.Title, p+1, pages)
			}
			shapes := pptxTitle(2, title) +
				pptxTable(3, 457200, 1524000, 11277600, s.Header, s.Rows[start:end])
			slides = append(slides, slideWrap(shapes))
		}
	}

	return slides
}

// RenderPPTX 将汇总数据渲染成 PowerPoint 简报 (.pptx) 字节流。
// (RenderPPTX renders the aggregated data into a PowerPoint presentation (.pptx) byte stream.)
func RenderPPTX(d Data) ([]byte, error) {
	slides := buildSlides(d)
	n := len(slides)

	// presentation.xml：幻灯片母片与幻灯片列表 (presentation.xml: master + slide id list)
	var sldIds strings.Builder
	for i := 0; i < n; i++ {
		// r:id 从 rId2 起（rId1 留给母片）(slide relationship ids start at rId2; rId1 is the master)
		sldIds.WriteString(fmt.Sprintf(`<p:sldId id="%d" r:id="rId%d"/>`, 256+i, i+2))
	}
	presentation := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<p:presentation xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main">
<p:sldMasterIdLst><p:sldMasterId id="2147483648" r:id="rId1"/></p:sldMasterIdLst>
<p:sldIdLst>%s</p:sldIdLst>
<p:sldSz cx="%d" cy="%d" type="screen16x9"/>
<p:notesSz cx="6858000" cy="9144000"/>
</p:presentation>`, sldIds.String(), slideCX, slideCY)

	// presentation.xml.rels：引用母片与各幻灯片 (references the master and each slide)
	var presRels strings.Builder
	presRels.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)
	presRels.WriteString(`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideMaster" Target="slideMasters/slideMaster1.xml"/>`)
	for i := 0; i < n; i++ {
		presRels.WriteString(fmt.Sprintf(
			`<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/slide" Target="slides/slide%d.xml"/>`,
			i+2, i+1))
	}
	presRels.WriteString(`</Relationships>`)

	// [Content_Types].xml (content types, one override per slide)
	var ct strings.Builder
	ct.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/ppt/presentation.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.presentation.main+xml"/>
<Override PartName="/ppt/slideMasters/slideMaster1.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slideMaster+xml"/>
<Override PartName="/ppt/slideLayouts/slideLayout1.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slideLayout+xml"/>
<Override PartName="/ppt/theme/theme1.xml" ContentType="application/vnd.openxmlformats-officedocument.theme+xml"/>`)
	for i := 0; i < n; i++ {
		ct.WriteString(fmt.Sprintf(
			`<Override PartName="/ppt/slides/slide%d.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slide+xml"/>`,
			i+1))
	}
	ct.WriteString(`</Types>`)

	files := []zipFile{
		{name: "[Content_Types].xml", content: ct.String()},
		{name: "_rels/.rels", content: pptxRootRels},
		{name: "ppt/presentation.xml", content: presentation},
		{name: "ppt/_rels/presentation.xml.rels", content: presRels.String()},
		{name: "ppt/theme/theme1.xml", content: pptxThemeXML},
		{name: "ppt/slideMasters/slideMaster1.xml", content: pptxSlideMasterXML},
		{name: "ppt/slideMasters/_rels/slideMaster1.xml.rels", content: pptxSlideMasterRels},
		{name: "ppt/slideLayouts/slideLayout1.xml", content: pptxSlideLayoutXML},
		{name: "ppt/slideLayouts/_rels/slideLayout1.xml.rels", content: pptxSlideLayoutRels},
	}
	for i, s := range slides {
		files = append(files, zipFile{name: fmt.Sprintf("ppt/slides/slide%d.xml", i+1), content: s})
		files = append(files, zipFile{name: fmt.Sprintf("ppt/slides/_rels/slide%d.xml.rels", i+1), content: pptxSlideRels})
	}

	return buildZip(files)
}
