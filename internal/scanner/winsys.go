package scanner

import (
	"os"
	"path/filepath"
	"runtime"
)

// ============================================================
// Windows Update 缓存扫描器 — 已安装的更新不再需要安装包
// ============================================================

type WinUpdateScanner struct{}

func NewWinUpdateScanner() *WinUpdateScanner {
	return &WinUpdateScanner{}
}

func (s *WinUpdateScanner) Name() string {
	return "Windows Update 缓存"
}

func (s *WinUpdateScanner) Description() string {
	return "Windows 更新已安装后遗留的安装包和缓存文件，位于 SoftwareDistribution\\Download。删除不影响系统运行，但会阻止回滚更新。"
}

func (s *WinUpdateScanner) Safety() SafetyLevel {
	return Safe
}

func (s *WinUpdateScanner) Scan() ([]FileItem, error) {
	var items []FileItem
	if runtime.GOOS != "windows" {
		return items, nil
	}

	windir := os.Getenv("WINDIR")
	if windir == "" {
		return items, nil
	}

	// Windows Update 下载缓存
	updateCache := filepath.Join(windir, "SoftwareDistribution", "Download")
	if pathExists(updateCache) {
		size := dirSize(updateCache)
		if size > 0 {
			items = append(items, FileItem{
				Path:     updateCache,
				Size:     size,
				Category: "Win更新缓存",
				Safety:   Safe,
				Reason:   "已安装的 Windows 更新不再需要安装包，删除后不影响系统运行",
			})
		}
	}

	// Delivery Optimization 文件（Windows Update 的 P2P 分发缓存）
	deliveryOpt := filepath.Join(windir, "SoftwareDistribution", "DeliveryOptimization")
	if pathExists(deliveryOpt) {
		size := dirSize(deliveryOpt)
		if size > 0 {
			items = append(items, FileItem{
				Path:     deliveryOpt,
				Size:     size,
				Category: "Win更新缓存",
				Safety:   Safe,
				Reason:   "传递优化文件，用于 P2P 更新分发，完成后即可删除",
			})
		}
	}

	return items, nil
}

// ============================================================
// Windows 错误报告扫描器
// ============================================================

type WERScanner struct{}

func NewWERScanner() *WERScanner {
	return &WERScanner{}
}

func (s *WERScanner) Name() string {
	return "Windows 错误报告"
}

func (s *WERScanner) Description() string {
	return "程序崩溃时 Windows 生成的错误报告文件。普通用户不需要这些诊断数据。"
}

func (s *WERScanner) Safety() SafetyLevel {
	return Safe
}

func (s *WERScanner) Scan() ([]FileItem, error) {
	var items []FileItem
	if runtime.GOOS != "windows" {
		return items, nil
	}

	programData := os.Getenv("PROGRAMDATA")
	if programData == "" {
		programData = "C:\\ProgramData"
	}

	localAppData := os.Getenv("LOCALAPPDATA")

	// Windows Error Reporting 存档
	werPaths := []string{
		filepath.Join(programData, "Microsoft", "Windows", "WER", "ReportArchive"),
		filepath.Join(programData, "Microsoft", "Windows", "WER", "ReportQueue"),
	}

	if localAppData != "" {
		werPaths = append(werPaths,
			filepath.Join(localAppData, "Microsoft", "Windows", "WER"),
			filepath.Join(localAppData, "CrashDumps"),
		)
	}

	for _, p := range werPaths {
		if !pathExists(p) {
			continue
		}
		size := dirSize(p)
		if size > 0 {
			items = append(items, FileItem{
				Path:     p,
				Size:     size,
				Category: "错误报告",
				Safety:   Safe,
				Reason:   "应用程序崩溃诊断文件，普通用户无需保留",
			})
		}
	}

	return items, nil
}

// ============================================================
// 缩略图缓存扫描器
// ============================================================

type ThumbnailScanner struct{}

func NewThumbnailScanner() *ThumbnailScanner {
	return &ThumbnailScanner{}
}

func (s *ThumbnailScanner) Name() string {
	return "缩略图缓存"
}

func (s *ThumbnailScanner) Description() string {
	return "Windows 资源管理器自动生成的缩略图缓存（thumbs.db）。删除后系统会在浏览文件夹时自动重建。"
}

func (s *ThumbnailScanner) Safety() SafetyLevel {
	return Safe
}

func (s *ThumbnailScanner) Scan() ([]FileItem, error) {
	var items []FileItem
	if runtime.GOOS != "windows" {
		return items, nil
	}

	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		return items, nil
	}

	// 缩略图缓存主目录
	thumbCache := filepath.Join(localAppData, "Microsoft", "Windows", "Explorer")
	if pathExists(thumbCache) {
		// 扫描 thumbcache_*.db 文件
		entries, _ := os.ReadDir(thumbCache)
		for _, entry := range entries {
			if !entry.IsDir() {
				info, err := entry.Info()
				if err != nil {
					continue
				}
				items = append(items, FileItem{
					Path:     filepath.Join(thumbCache, entry.Name()),
					Size:     info.Size(),
					Category: "缩略图缓存",
					Safety:   Safe,
					Reason:   "缩略图缓存，系统会在浏览文件夹时自动重建",
				})
			}
		}
	}

	// 扫描各目录下的 thumbs.db
	userProfile := os.Getenv("USERPROFILE")
	if userProfile != "" {
		picDirs := []string{"Pictures", "Downloads", "Documents"}
		for _, dir := range picDirs {
			thumbsPath := filepath.Join(userProfile, dir, "thumbs.db")
			if pathExists(thumbsPath) {
				info, _ := os.Stat(thumbsPath)
				items = append(items, FileItem{
					Path:     thumbsPath,
					Size:     info.Size(),
					Category: "缩略图缓存",
					Safety:   Safe,
					Reason:   "文件夹缩略图缓存文件，自动重建",
				})
			}
		}
	}

	return items, nil
}

// ============================================================
// Windows 日志文件扫描器
// ============================================================

type LogScanner struct{}

func NewLogScanner() *LogScanner {
	return &LogScanner{}
}

func (s *LogScanner) Name() string {
	return "Windows 日志文件"
}

func (s *LogScanner) Description() string {
	return "系统和应用程序产生的旧日志文件（.log）。一般用户不需要查看，但排查问题时可能需要。建议清理前确认。"
}

func (s *LogScanner) Safety() SafetyLevel {
	return Caution
}

func (s *LogScanner) Scan() ([]FileItem, error) {
	var items []FileItem
	if runtime.GOOS != "windows" {
		return items, nil
	}

	windir := os.Getenv("WINDIR")
	if windir == "" {
		return items, nil
	}

	// Windows 日志目录（只统计大小，不深入扫描每个文件）
	logPaths := []string{
		filepath.Join(windir, "Logs"),
		filepath.Join(windir, "System32", "LogFiles"),
		filepath.Join(windir, "Panther"),        // Windows 安装日志
		filepath.Join(windir, "debug"),           // 调试日志
		filepath.Join(windir, "Minidump"),        // 内存转储
		filepath.Join(windir, "LiveKernelReports"), // 内核转储
	}

	for _, p := range logPaths {
		if !pathExists(p) {
			continue
		}
		size := dirSize(p)
		if size > 0 {
			items = append(items, FileItem{
				Path:     p,
				Size:     size,
				Category: "日志文件",
				Safety:   Caution,
				Reason:   "系统和应用程序日志，一般用户无需保留。如遇系统问题建议暂留",
			})
		}
	}

	// DirectX 着色器缓存 — 安全可删，游戏会自动重建
	dxCache := filepath.Join(windir, "System32", "D3DSCache")
	if pathExists(dxCache) {
		size := dirSize(dxCache)
		if size > 0 {
			items = append(items, FileItem{
				Path:     dxCache,
				Size:     size,
				Category: "日志文件",
				Safety:   Safe,
				Reason:   "DirectX 着色器缓存，游戏运行时会自动重建",
			})
		}
	}

	return items, nil
}
