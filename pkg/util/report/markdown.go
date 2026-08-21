package report

import (
	"fmt"
	"strings"
)

// mdEscape 转义 Markdown 表格中会破坏排版的字符 (Escape characters that would break a Markdown table cell)
func mdEscape(s string) string {
	if s == "" {
		return " "
	}
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}

// RenderMarkdown 将汇总数据渲染成 Markdown 文本。
// (RenderMarkdown renders the aggregated data into Markdown text.)
func RenderMarkdown(d Data) []byte {
	var b strings.Builder

	b.WriteString(fmt.Sprintf("# %s\n\n", d.Title))
	b.WriteString(fmt.Sprintf("> 生成时间 (Generated at): %s　|　CF 版本 (Version): %s\n\n", d.GeneratedAt, d.ToolVersion))

	// 概览 (Overview)
	b.WriteString("## 概览 (Overview)\n\n")
	b.WriteString("| 资源类型 (Resource) | 数量 (Count) |\n")
	b.WriteString("| --- | --- |\n")
	for _, row := range d.Summary {
		b.WriteString(fmt.Sprintf("| %s | %s |\n", mdEscape(row[0]), mdEscape(row[1])))
	}
	b.WriteString("\n")

	// 各章节 (Sections)
	for i, s := range d.Sections {
		b.WriteString(fmt.Sprintf("## %d. %s（%d）\n\n", i+1, s.Title, s.Count()))
		if s.Count() == 0 {
			b.WriteString("_暂无数据 (No data collected)_\n\n")
			continue
		}
		b.WriteString("| " + strings.Join(escapeSlice(s.Header), " | ") + " |\n")
		b.WriteString("| " + strings.Repeat("--- | ", len(s.Header)) + "\n")
		for _, row := range s.Rows {
			b.WriteString("| " + strings.Join(escapeSlice(row), " | ") + " |\n")
		}
		b.WriteString("\n")
	}

	return []byte(b.String())
}

func escapeSlice(in []string) []string {
	out := make([]string, len(in))
	for i, v := range in {
		out[i] = mdEscape(v)
	}
	return out
}
