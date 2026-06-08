package ui

import "github.com/charmbracelet/lipgloss"

var (
	// 基础色板
	primary    = lipgloss.Color("#4A90D9") // 蓝
	secondary  = lipgloss.Color("#6C5CE7") // 紫
	success    = lipgloss.Color("#00D2A0") // 绿
	warning    = lipgloss.Color("#F9CA24") // 黄
	danger     = lipgloss.Color("#FF6B6B") // 红
	dimmed     = lipgloss.Color("#636E72") // 灰
	background = lipgloss.Color("#1E1E2E") // 深蓝黑背景
	foreground = lipgloss.Color("#CDD6F4") // 浅色文本
	highlight  = lipgloss.Color("#2D2D3F") // 选中行背景

	// 标题样式
	TitleStyle = lipgloss.NewStyle().
			Foreground(primary).
			Bold(true).
			Padding(0, 1)

	// 副标题
	SubtitleStyle = lipgloss.NewStyle().
			Foreground(dimmed).
			Italic(true)

	// 边框
	BorderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(primary).
			Padding(0, 1)

	// 选中项
	SelectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(primary).
			Bold(true).
			Padding(0, 1)

	// 普通项
	NormalStyle = lipgloss.NewStyle().
			Foreground(foreground).
			Padding(0, 1)

	// 安全标签
	SafeStyle = lipgloss.NewStyle().
			Foreground(success).
			Bold(true)

	// 建议清理标签
	CautionStyle = lipgloss.NewStyle().
			Foreground(warning).
			Bold(true)

	// 统计数字
	CountStyle = lipgloss.NewStyle().
			Foreground(primary).
			Bold(true)

	// 大小数字
	SizeStyle = lipgloss.NewStyle().
			Foreground(success).
			Bold(true)

	// 底部栏
	FooterStyle = lipgloss.NewStyle().
			Foreground(dimmed).
			Padding(0, 1)

	// 确认按钮
	ConfirmStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(success).
			Bold(true).
			Padding(0, 2)

	// 取消按钮
	CancelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(danger).
			Padding(0, 2)

	// 完成消息
	DoneStyle = lipgloss.NewStyle().
			Foreground(success).
			Bold(true).
			Padding(0, 1)

	// 错误消息
	ErrorStyle = lipgloss.NewStyle().
			Foreground(danger).
			Padding(0, 1)
)
