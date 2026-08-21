// Package report 将 CF 自动收集并缓存的云上资源数据汇总，
// 并按照内置版型渲染成简报母片 (PPTX)、Word 架构 (DOCX)、Markdown、HTML 等格式。
// (Package report aggregates the cloud resource data that CF has automatically
// collected and cached, then renders it into built-in templates such as a
// presentation master (PPTX), a Word structure (DOCX), Markdown and HTML.)
package report

import (
	"strconv"
	"time"

	"github.com/teamssix/cf/pkg/util/database"
	"github.com/teamssix/cf/pkg/util/global"
	"github.com/teamssix/cf/pkg/util/pubutil"
)

// Section 表示报告中的一个资源章节，含表头和多行数据。
// (Section represents one resource chapter of the report with a header row and body rows.)
type Section struct {
	// Title 章节标题 (chapter title)
	Title string
	// Header 表头 (table header)
	Header []string
	// Rows 表格数据行 (table body rows)
	Rows [][]string
}

// Count 返回该章节的数据条数 (Return the number of data rows in the section)
func (s Section) Count() int {
	return len(s.Rows)
}

// Data 是渲染报告所需的全部汇总数据 (Data holds all aggregated data required to render the report)
type Data struct {
	// Title 报告标题 (report title)
	Title string
	// GeneratedAt 报告生成时间 (report generation time)
	GeneratedAt string
	// ToolVersion 生成报告所用的 CF 版本 (CF version used to generate the report)
	ToolVersion string
	// Sections 各资源章节 (resource chapters)
	Sections []Section
	// Summary 概览统计，每一项为 [指标名称, 数值] (overview stats, each item is [metric name, value])
	Summary [][]string
}

// providerName 根据 provider key 返回可读名称，未知则原样返回。
// (providerName returns a human readable name for a provider key, or the key itself when unknown.)
func providerName(provider string) string {
	if name, ok := global.CloudProviderMap[provider]; ok {
		return name
	}
	if provider == "" {
		return "未知 (Unknown)"
	}
	return provider
}

// Collect 从本地缓存数据库中汇总所有云厂商已收集的资源数据。
// unmask 为 false 时会对访问密钥、登录口令等敏感信息做脱敏处理。
// (Collect aggregates all cloud resources that have been gathered into the local
// cache database. When unmask is false it masks sensitive values such as access
// keys and console passwords.)
func Collect(title string, unmask bool) Data {
	if title == "" {
		title = "云上资产汇总报告 (Cloud Asset Report)"
	}

	configList := database.SelectAllConfig()

	// akIndex 用于把 AccessKeyId 映射回云厂商及别名。
	// (akIndex maps an AccessKeyId back to its cloud provider and alias.)
	type akMeta struct {
		provider string
		alias    string
	}
	akIndex := make(map[string]akMeta, len(configList))
	for _, c := range configList {
		akIndex[c.AccessKeyId] = akMeta{provider: c.Provider, alias: c.Alias}
	}
	metaOf := func(ak string) akMeta {
		if m, ok := akIndex[ak]; ok {
			return m
		}
		return akMeta{}
	}
	showAK := func(ak string) string {
		if unmask {
			return ak
		}
		return pubutil.MaskAK(ak)
	}
	showSecret := func(s string) string {
		if unmask || s == "" {
			return s
		}
		return "******"
	}

	data := Data{
		Title:       title,
		GeneratedAt: time.Now().Format("2006-01-02 15:04:05"),
		ToolVersion: global.Version,
	}

	// 访问密钥章节 (Access keys chapter)
	akSection := Section{
		Title:  "访问密钥 (Access Keys)",
		Header: []string{"序号 (SN)", "云厂商 (Provider)", "别名 (Alias)", "访问密钥 ID (Access Key ID)", "使用中 (In Use)"},
	}
	for i, c := range configList {
		inUse := "否 (No)"
		if c.InUse {
			inUse = "是 (Yes)"
		}
		akSection.Rows = append(akSection.Rows, []string{
			strconv.Itoa(i + 1), providerName(c.Provider), c.Alias, showAK(c.AccessKeyId), inUse,
		})
	}
	data.Sections = append(data.Sections, akSection)

	// 对象存储章节 (Object storage chapter)
	ossSection := Section{
		Title:  "对象存储 (Object Storage)",
		Header: []string{"序号 (SN)", "云厂商 (Provider)", "名称 (Name)", "访问控制 (ACL)", "对象数量 (Objects)", "大小 (Size)", "区域 (Region)", "地址 (URL)"},
	}
	for i, v := range database.SelectAllOSSCache() {
		m := metaOf(v.AccessKeyId)
		ossSection.Rows = append(ossSection.Rows, []string{
			strconv.Itoa(i + 1), providerName(m.provider), v.Name, v.BucketACL, v.ObjectNumber, v.ObjectSize, v.Region, v.BucketURL,
		})
	}
	data.Sections = append(data.Sections, ossSection)

	// 云主机章节 (Elastic compute instances chapter)
	ecsSection := Section{
		Title:  "云主机 (Compute Instances)",
		Header: []string{"序号 (SN)", "云厂商 (Provider)", "实例 ID (Instance ID)", "名称 (Name)", "系统 (OS)", "状态 (Status)", "内网 IP (Private IP)", "公网 IP (Public IP)", "区域 (Region)"},
	}
	for i, v := range database.SelectAllECSCache() {
		m := metaOf(v.AccessKeyId)
		ecsSection.Rows = append(ecsSection.Rows, []string{
			strconv.Itoa(i + 1), providerName(m.provider), v.InstanceId, v.InstanceName, v.OSName, v.Status, v.PrivateIpAddress, v.PublicIpAddress, v.RegionId,
		})
	}
	data.Sections = append(data.Sections, ecsSection)

	// 数据库章节 (Database instances chapter)
	rdsSection := Section{
		Title:  "数据库 (Databases)",
		Header: []string{"序号 (SN)", "云厂商 (Provider)", "实例 ID (Instance ID)", "引擎 (Engine)", "版本 (Version)", "状态 (Status)", "区域 (Region)"},
	}
	for i, v := range database.SelectAllRDSCache() {
		m := metaOf(v.AccessKeyId)
		rdsSection.Rows = append(rdsSection.Rows, []string{
			strconv.Itoa(i + 1), providerName(m.provider), v.DBInstanceId, v.Engine, v.EngineVersion, v.DBInstanceStatus, v.RegionId,
		})
	}
	data.Sections = append(data.Sections, rdsSection)

	// 控制台接管章节 (Console takeover chapter)
	consoleSection := Section{
		Title:  "控制台接管 (Console Takeover)",
		Header: []string{"序号 (SN)", "云厂商 (Provider)", "用户名 (Username)", "口令 (Password)", "登录地址 (Login URL)", "创建时间 (Created At)"},
	}
	for i, v := range database.SelectAllTakeoverConsoleCache() {
		consoleSection.Rows = append(consoleSection.Rows, []string{
			strconv.Itoa(i + 1), providerName(v.Provider), v.UserName, showSecret(v.Password), v.LoginUrl, v.CreateTime,
		})
	}
	data.Sections = append(data.Sections, consoleSection)

	// 概览统计 (Overview statistics)
	for _, s := range data.Sections {
		data.Summary = append(data.Summary, []string{s.Title, strconv.Itoa(s.Count())})
	}

	return data
}
