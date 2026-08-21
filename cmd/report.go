package cmd

import (
	"fmt"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/teamssix/cf/pkg/util/report"
)

var (
	reportFormat string
	reportOutput string
	reportTitle  string
	reportUnmask bool
)

func init() {
	RootCmd.AddCommand(reportCmd)
	reportCmd.Flags().StringVarP(&reportFormat, "format", "f", "md", "报告格式，逗号分隔 (Report formats, comma-separated) [md|html|docx|pptx|all]")
	reportCmd.Flags().StringVarP(&reportOutput, "output", "o", "", "输出文件前缀，默认 cf-report-<时间戳> (Output file prefix, default cf-report-<timestamp>)")
	reportCmd.Flags().StringVarP(&reportTitle, "title", "t", "", "报告标题 (Report title)")
	reportCmd.Flags().BoolVar(&reportUnmask, "unmask", false, "输出完整的访问密钥与口令，默认脱敏 (Output full access keys and passwords, masked by default)")
}

var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "将已收集的资源数据汇总成简报母片或 Word 报告 (Aggregate collected resources into a presentation or Word report)",
	Long: `将 CF 已经收集并缓存的云上资源数据（访问密钥、对象存储、云主机、数据库、控制台接管等）
按内置版型汇总导出为简报母片 (PPTX)、Word 架构 (DOCX)、Markdown 或 HTML。

(Aggregate the cloud resources CF has already collected and cached — access keys,
object storage, compute instances, databases, console takeover — into a built-in
template exported as a presentation master (PPTX), Word structure (DOCX), Markdown
or HTML.)

数据来源于本地缓存，请先运行 cf <provider> ls / perm / console 等命令收集数据。
(Data comes from the local cache; run cf <provider> ls / perm / console first to gather it.)`,
	Example: `  cf report
  cf report -f pptx
  cf report -f docx,pptx,md,html -o ./out/assets
  cf report -f all --title "红队云上资产汇总" --unmask`,
	Run: func(cmd *cobra.Command, args []string) {
		formats := parseFormats(reportFormat)
		if len(formats) == 0 {
			log.Warnln("未指定有效的报告格式 (No valid report format specified)")
			return
		}

		output := reportOutput
		if output == "" {
			output = fmt.Sprintf("cf-report-%s", time.Now().Format("20060102-150405"))
		}

		data := report.Collect(reportTitle, reportUnmask)

		total := 0
		for _, s := range data.Sections {
			total += s.Count()
		}
		if total == 0 {
			log.Warnln("本地缓存中未找到任何资源数据，请先运行 cf <provider> ls / perm / console 等命令收集数据。(No resource data found in the local cache; run cf <provider> ls / perm / console to gather data first.)")
		}

		paths, err := report.Generate(data, formats, output)
		if err != nil {
			log.Errorf("生成报告时出错 (Error while generating report): %v", err)
		}
		for _, p := range paths {
			log.Infof("报告已生成 (Report generated): %s", p)
		}
		if len(paths) > 0 {
			log.Infoln("您可以打开生成的文件，按需要调整版型后使用。(You can open the generated files and adjust the template as needed.)")
		}
	},
}

// parseFormats 解析格式字符串，支持 all 与逗号分隔，并去重。
// (parseFormats parses the format string, supporting "all" and comma-separated values, deduplicated.)
func parseFormats(s string) []string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "all" {
		return append([]string{}, report.SupportedFormats...)
	}
	seen := make(map[string]bool)
	var out []string
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "all" {
			return append([]string{}, report.SupportedFormats...)
		}
		if part == "" || seen[part] {
			continue
		}
		seen[part] = true
		out = append(out, part)
	}
	return out
}
