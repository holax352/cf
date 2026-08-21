package report

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// SupportedFormats 是当前支持的报告格式 (currently supported report formats)
var SupportedFormats = []string{"md", "html", "docx", "pptx"}

// render 按格式渲染报告字节流 (Render report bytes for the given format)
func render(format string, d Data) ([]byte, error) {
	switch format {
	case "md", "markdown":
		return RenderMarkdown(d), nil
	case "html", "htm":
		return RenderHTML(d)
	case "docx", "word":
		return RenderDOCX(d)
	case "pptx", "ppt":
		return RenderPPTX(d)
	default:
		return nil, fmt.Errorf("不支持的格式 (unsupported format): %s", format)
	}
}

// extOf 返回格式对应的文件扩展名 (Return the file extension for a format)
func extOf(format string) string {
	switch format {
	case "md", "markdown":
		return "md"
	case "html", "htm":
		return "html"
	case "docx", "word":
		return "docx"
	case "pptx", "ppt":
		return "pptx"
	default:
		return format
	}
}

// Generate 按指定格式列表渲染报告并写入以 outputPrefix 为前缀的文件，返回生成的文件路径。
// (Generate renders the report in the requested formats, writes each to a file
// prefixed by outputPrefix, and returns the paths of the files written.)
func Generate(d Data, formats []string, outputPrefix string) ([]string, error) {
	if dir := filepath.Dir(outputPrefix); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return nil, err
		}
	}
	var written []string
	for _, f := range formats {
		f = strings.ToLower(strings.TrimSpace(f))
		if f == "" {
			continue
		}
		content, err := render(f, d)
		if err != nil {
			return written, err
		}
		path := fmt.Sprintf("%s.%s", outputPrefix, extOf(f))
		if err := os.WriteFile(path, content, 0600); err != nil {
			return written, err
		}
		written = append(written, path)
	}
	return written, nil
}
