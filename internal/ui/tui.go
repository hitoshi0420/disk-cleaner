package ui

import (
	"disk-cleaner/internal/cleaner"
	"disk-cleaner/internal/scanner"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// 应用状态
type appState int

const (
	stateMenu    appState = iota
	stateScanning
	stateResults
	stateDone
)

// 扫描任务消息
type scanDoneMsg struct {
	index int
	items []scanner.FileItem
	err   error
}

// 进度刷新消息
type tickMsg struct{}

// 已注册的扫描器定义
type scannerDef struct {
	Enabled bool
	New     func() scanner.Scanner
}

var allScanners = []scannerDef{
	{true, func() scanner.Scanner { return scanner.NewTempScanner() }},
	{true, func() scanner.Scanner { return scanner.NewRecycleScanner() }},
	{true, func() scanner.Scanner { return scanner.NewBrowserScanner() }},
	{true, func() scanner.Scanner { return scanner.NewWinUpdateScanner() }},
	{true, func() scanner.Scanner { return scanner.NewWERScanner() }},
	{true, func() scanner.Scanner { return scanner.NewThumbnailScanner() }},
	{true, func() scanner.Scanner { return scanner.NewLogScanner() }},
}

// 扫描任务状态
type scanTask struct {
	name   string
	status string // "waiting", "running", "done"
	count  int
	err    error
}

// 主模型
type model struct {
	state   appState
	width   int
	height  int
	cursor  int
	spinner spinner.Model

	// 扫描
	scannerInsts  []scanner.Scanner
	tasks         []scanTask
	allResults    []scanner.FileItem
	scanningIndex int
	totalFound    int64
	scanStarted   time.Time

	// 结果
	modeCursor int // 0=回收站, 1=永久
	cleanStats *cleaner.Stats
	cleanErr   error

	// 进度条
	progress progress.Model
	percent  float64
}

// menu choices
var menuChoices = []string{
	"一键扫描 (推荐)",
	"自定义选择扫描项",
	"查看各扫描项说明",
	"快速清空回收站",
	"退出",
}

func NewModel() model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(primary)

	p := progress.New(
		progress.WithDefaultGradient(),
		progress.WithoutPercentage(),
	)

	return model{
		state:    stateMenu,
		spinner:  s,
		progress: p,
	}
}

// ============================================================
// Bubble Tea 接口
// ============================================================

type App struct{}

func NewApp() *App {
	return &App{}
}

func (a *App) Run() {
	m := NewModel()
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("启动失败: %v\n", err)
	}
}

func (m model) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			if m.state == stateMenu {
				return m, tea.Quit
			}
			if m.state == stateResults || m.state == stateDone {
				m.state = stateMenu
				m.cursor = 0
				return m, nil
			}

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			if m.state == stateMenu && m.cursor < len(menuChoices)-1 {
				m.cursor++
			}
			if m.state == stateResults && m.cursor < 1 {
				m.cursor++
			}

		case "enter", " ":
			return m.handleEnter()
		}

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case scanDoneMsg:
		return m.handleScanDone(msg)

	case tickMsg:
		return m.handleTick()

	case progress.FrameMsg:
		progressModel, cmd := m.progress.Update(msg)
		m.progress = progressModel.(progress.Model)
		return m, cmd
	}

	return m, nil
}

// ============================================================
// 按键处理
// ============================================================
func (m model) handleEnter() (tea.Model, tea.Cmd) {
	switch m.state {
	case stateMenu:
		switch m.cursor {
		case 0:
			return m.startQuickScan()
		case 1:
			return m.startCustomScan()
		case 2:
			return m.showInfo()
		case 3:
			return m.quickRecycle()
		case 4:
			return m, tea.Quit
		}

	case stateResults:
		return m.confirmClean()
	}

	return m, nil
}

// ============================================================
// 一键扫描
// ============================================================
func (m model) startQuickScan() (tea.Model, tea.Cmd) {
	m.state = stateScanning
	m.cursor = 0
	m.scanStarted = time.Now()
	m.percent = 0
	m.totalFound = 0
	m.allResults = nil

	// 启用所有扫描器
	m.tasks = make([]scanTask, len(allScanners))
	m.scannerInsts = make([]scanner.Scanner, len(allScanners))
	for i, s := range allScanners {
		inst := s.New()
		m.scannerInsts[i] = inst
		m.tasks[i] = scanTask{name: inst.Name(), status: "waiting"}
	}

	var cmds []tea.Cmd
	for i := range m.scannerInsts {
		idx := i
		cmds = append(cmds, func() tea.Msg {
			items, err := m.scannerInsts[idx].Scan()
			return scanDoneMsg{index: idx, items: items, err: err}
		})
	}

	cmds = append(cmds, tickCmd())
	return m, tea.Batch(cmds...)
}

// ============================================================
// 自定义扫描
// ============================================================
func (m model) startCustomScan() (tea.Model, tea.Cmd) {
	// 检查是否有已启用的扫描器
	enabledCount := 0
	for _, s := range allScanners {
		if s.Enabled {
			enabledCount++
		}
	}
	if enabledCount == 0 {
		return m, nil
	}

	m.state = stateScanning
	m.cursor = 0
	m.scanStarted = time.Now()
	m.percent = 0
	m.totalFound = 0
	m.allResults = nil

	m.tasks = nil
	m.scannerInsts = nil

	var cmds []tea.Cmd
	for i, s := range allScanners {
		if !s.Enabled {
			continue
		}
		inst := s.New()
		idx := len(m.scannerInsts)
		m.scannerInsts = append(m.scannerInsts, inst)
		m.tasks = append(m.tasks, scanTask{name: inst.Name(), status: "waiting"})
		_ = i

		scanIdx := idx
		sc := inst
		cmds = append(cmds, func() tea.Msg {
			items, err := sc.Scan()
			return scanDoneMsg{index: scanIdx, items: items, err: err}
		})
	}

	if len(cmds) == 0 {
		return m, nil
	}

	cmds = append(cmds, tickCmd())
	return m, tea.Batch(cmds...)
}

// ============================================================
// 扫描完成处理
// ============================================================
func (m model) handleScanDone(msg scanDoneMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		m.tasks[msg.index].status = "error"
		m.tasks[msg.index].err = msg.err
	} else {
		m.tasks[msg.index].status = "done"
		m.tasks[msg.index].count = len(msg.items)
		m.allResults = append(m.allResults, msg.items...)
		m.totalFound += int64(len(msg.items))
	}

	// 更新进度
	done := 0
	for _, t := range m.tasks {
		if t.status == "done" || t.status == "error" {
			done++
		}
	}
	m.percent = float64(done) / float64(len(m.tasks))

	// 检查是否全部完成
	allDone := true
	for _, t := range m.tasks {
		if t.status == "waiting" || t.status == "running" {
			allDone = false
			break
		}
	}

	if allDone {
		// 扫描全部完成，切换到结果页
		if len(m.allResults) == 0 {
			// 没有可清理项，直接返回菜单
			m.state = stateMenu
			m.cursor = 0
			return m, nil
		}
		m.state = stateResults
		m.cursor = 0
	}

	return m, nil
}

// ============================================================
// 进度刷新
// ============================================================
func (m model) handleTick() (tea.Model, tea.Cmd) {
	if m.state != stateScanning {
		return m, nil
	}

	// 标记当前正在运行的任务
	for i := range m.tasks {
		if m.tasks[i].status == "waiting" {
			m.tasks[i].status = "running"
			break
		}
	}

	// 模拟进度条微动
	m.progress.SetPercent(m.percent)

	return m, tickCmd()
}

// ============================================================
// 信息页
// ============================================================
func (m model) showInfo() (tea.Model, tea.Cmd) {
	m.state = stateDone // 复用 done 状态来显示信息
	return m, nil
}

// ============================================================
// 快速清空回收站
// ============================================================
func (m model) quickRecycle() (tea.Model, tea.Cmd) {
	rs := scanner.NewRecycleScanner()
	items, _ := rs.Scan()
	if len(items) == 0 {
		return m, nil
	}

	stats, err := cleaner.CleanFiles(items, cleaner.ModeRecycle)
	m.cleanStats = stats
	m.cleanErr = err
	m.state = stateDone
	return m, nil
}

// ============================================================
// 确认清理
// ============================================================
func (m model) confirmClean() (tea.Model, tea.Cmd) {
	mode := cleaner.ModeRecycle
	if m.modeCursor == 1 {
		mode = cleaner.ModeDirect
	}

	stats, err := cleaner.CleanFiles(m.allResults, mode)
	m.cleanStats = stats
	m.cleanErr = err
	m.state = stateDone
	return m, nil
}

// ============================================================
// 视图渲染
// ============================================================
func (m model) View() string {
	switch m.state {
	case stateMenu:
		return m.viewMenu()
	case stateScanning:
		return m.viewScanning()
	case stateResults:
		return m.viewResults()
	case stateDone:
		return m.viewDone()
	default:
		return "加载中..."
	}
}

// 主菜单
func (m model) viewMenu() string {
	var b strings.Builder

	// 标题
	b.WriteString(TitleStyle.Render("磁盘清理工具 v3.0"))
	b.WriteString("\n")
	b.WriteString(SubtitleStyle.Render("只清理确认无用的数据 · 安全第一"))
	b.WriteString("\n\n")

	// 菜单项
	for i, choice := range menuChoices {
		cursor := "  "
		if m.cursor == i {
			cursor = "> "
		}

		style := NormalStyle
		if m.cursor == i {
			style = SelectedStyle
		}

		label := fmt.Sprintf("%s%s", cursor, choice)
		b.WriteString(style.Render(label))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(FooterStyle.Render("↑↓ 选择  Enter 确认  q 退出"))

	return centerBox(m.width, m.height, b.String())
}

// 扫描中
func (m model) viewScanning() string {
	var b strings.Builder

	b.WriteString(TitleStyle.Render("正在扫描..."))
	b.WriteString("\n")
	b.WriteString(SubtitleStyle.Render(fmt.Sprintf("已运行 %.0f 秒", time.Since(m.scanStarted).Seconds())))
	b.WriteString("\n\n")

	// 各扫描器状态
	for _, task := range m.tasks {
		var icon, style string
		switch task.status {
		case "done":
			icon = "✓"
			style = lipgloss.NewStyle().Foreground(success).Render(fmt.Sprintf("  %s %s — 发现 %d 项", icon, task.name, task.count))
		case "running":
			icon = m.spinner.View()
			style = lipgloss.NewStyle().Foreground(primary).Render(fmt.Sprintf("  %s %s — 扫描中...", icon, task.name))
		case "error":
			icon = "✗"
			style = lipgloss.NewStyle().Foreground(danger).Render(fmt.Sprintf("  %s %s — 失败: %v", icon, task.name, task.err))
		default:
			icon = "○"
			style = lipgloss.NewStyle().Foreground(dimmed).Render(fmt.Sprintf("  %s %s — 等待中", icon, task.name))
		}
		b.WriteString(style)
		b.WriteString("\n")
	}

	b.WriteString("\n")

	// 进度条
	b.WriteString(m.progress.ViewAs(m.percent))
	b.WriteString("\n\n")

	// 已发现数量
	found := m.totalFound
	b.WriteString(CountStyle.Render(fmt.Sprintf("  已发现 %d 个可清理项", found)))

	b.WriteString("\n\n")
	b.WriteString(FooterStyle.Render("q 返回主菜单 (扫描会继续在后台执行)"))

	return centerBox(m.width, m.height, b.String())
}

// 扫描结果
func (m model) viewResults() string {
	var b strings.Builder

	b.WriteString(TitleStyle.Render("扫描结果"))
	b.WriteString("\n\n")

	// 按分类汇总
	type catSummary struct {
		Name   string
		Safety scanner.SafetyLevel
		Count  int
		Size   int64
	}

	catMap := make(map[string]*catSummary)
	var grandTotal int64
	for _, item := range m.allResults {
		key := item.Category
		if _, ok := catMap[key]; !ok {
			catMap[key] = &catSummary{Name: key, Safety: item.Safety}
		}
		catMap[key].Count++
		catMap[key].Size += item.Size
		grandTotal += item.Size
	}

	// 表头
	header := lipgloss.NewStyle().
		Foreground(dimmed).
		Bold(true).
		Render(fmt.Sprintf("  %-18s  %5s  %10s  %s", "类别", "数量", "大小", "安全"))
	b.WriteString(header)
	b.WriteString("\n")
	b.WriteString("  ────────────────────────────────────────────────")
	b.WriteString("\n")

	for _, c := range catMap {
		safety := SafeStyle.Render("🟢 安全")
		if c.Safety == scanner.Caution {
			safety = CautionStyle.Render("🟡 建议")
		}
		row := fmt.Sprintf("  %-18s  %5d  %10s  %s",
			c.Name, c.Count, scanner.FormatSize(c.Size), safety)
		b.WriteString(NormalStyle.Render(row))
		b.WriteString("\n")
	}

	b.WriteString("  ────────────────────────────────────────────────")
	b.WriteString("\n")
	totalLine := fmt.Sprintf("  %-18s  %5d  %10s", "合计", len(m.allResults), scanner.FormatSize(grandTotal))
	b.WriteString(lipgloss.NewStyle().Foreground(foreground).Bold(true).Render(totalLine))
	b.WriteString("\n\n")

	// 清理模式选择
	modeChoices := []string{"移至回收站 (推荐)", "永久删除 (不可恢复)"}
	for i, choice := range modeChoices {
		cursor := "  "
		if m.modeCursor == i {
			cursor = "> "
		}
		style := NormalStyle
		if m.modeCursor == i {
			style = SelectedStyle
		}
		b.WriteString(style.Render(cursor + choice))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(FooterStyle.Render("↑↓ 切换模式  Enter 确认清理  q 返回菜单"))

	return centerBox(m.width, m.height, b.String())
}

// 完成页
func (m model) viewDone() string {
	var b strings.Builder

	if m.cleanStats != nil {
		b.WriteString(TitleStyle.Render("清理完成"))
		b.WriteString("\n\n")

		modeText := "移至回收站"
		if m.cleanStats.Mode == cleaner.ModeDirect {
			modeText = "永久删除"
		}

		lines := []string{
			fmt.Sprintf("  清理模式: %s", modeText),
			fmt.Sprintf("  扫描总数: %d 个文件", m.cleanStats.TotalFiles),
			fmt.Sprintf("  可清理空间: %s", scanner.FormatSize(m.cleanStats.TotalSize)),
			"",
			fmt.Sprintf("  实际清理: %d 个文件", m.cleanStats.CleanedFiles),
			fmt.Sprintf("  释放空间: %s", scanner.FormatSize(m.cleanStats.CleanedSize)),
		}

		if m.cleanStats.FailedFiles > 0 {
			lines = append(lines, fmt.Sprintf("  失败: %d 个", m.cleanStats.FailedFiles))
		}

		for _, line := range lines {
			b.WriteString(NormalStyle.Render(line))
			b.WriteString("\n")
		}

		if m.cleanStats.Mode == cleaner.ModeRecycle && m.cleanStats.CleanedFiles > 0 {
			b.WriteString("\n")
			b.WriteString(CautionStyle.Render("  💡 文件已移至回收站，如有需要可恢复"))
		}
	} else {
		// 显示信息页（扫描器说明）
		b.WriteString(TitleStyle.Render("扫描项说明"))
		b.WriteString("\n\n")

		for _, s := range allScanners {
			inst := s.New()
			safety := SafeStyle.Render("🟢 安全")
			if inst.Safety() == scanner.Caution {
				safety = CautionStyle.Render("🟡 建议")
			}
			b.WriteString(lipgloss.NewStyle().Bold(true).Render(fmt.Sprintf("  %s  %s", safety, inst.Name())))
			b.WriteString("\n")
			b.WriteString(NormalStyle.Render(fmt.Sprintf("  %s", inst.Description())))
			b.WriteString("\n\n")
		}

		b.WriteString("  ────────────────────────────────────────────────")
		b.WriteString("\n")
		b.WriteString(SafeStyle.Render("  🟢 安全 — 100%确认无用"))
		b.WriteString("\n")
		b.WriteString(CautionStyle.Render("  🟡 建议 — 大概率无用，建议确认"))
	}

	b.WriteString("\n\n")
	b.WriteString(FooterStyle.Render("q 返回主菜单"))

	return centerBox(m.width, m.height, b.String())
}

// ============================================================
// 辅助函数
// ============================================================

// 居中对齐一个块
func centerBox(width, height int, content string) string {
	contentWidth := maxLineWidth(content)
	contentHeight := strings.Count(content, "\n") + 1

	// 如果没有获取到窗口大小，直接返回内容
	if width <= 0 || height <= 0 {
		return content
	}

	var b strings.Builder

	topPadding := (height - contentHeight) / 2
	if topPadding < 0 {
		topPadding = 0
	}

	for i := 0; i < topPadding; i++ {
		b.WriteString("\n")
	}

	lines := strings.Split(content, "\n")
	for _, line := range lines {
		lineLen := lipgloss.Width(line)
		leftPad := (width - contentWidth) / 2
		if leftPad < 0 {
			leftPad = 0
		}
		rightPad := width - leftPad - lineLen
		if rightPad < 0 {
			rightPad = 0
		}
		b.WriteString(strings.Repeat(" ", leftPad))
		b.WriteString(line)
		if rightPadding := rightPad; rightPadding > 0 {
			b.WriteString(strings.Repeat(" ", rightPadding))
		}
		b.WriteString("\n")
	}

	return b.String()
}

func maxLineWidth(s string) int {
	max := 0
	for _, line := range strings.Split(s, "\n") {
		w := lipgloss.Width(line)
		if w > max {
			max = w
		}
	}
	return max
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Millisecond*200, func(t time.Time) tea.Msg {
		return tickMsg{}
	})
}
