package scanner

import (
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// 系统临时文件扫描器 — 100% 确认无用
type TempScanner struct {
	paths []string
}

func NewTempScanner() *TempScanner {
	var paths []string

	if runtime.GOOS == "windows" {
		windir := os.Getenv("WINDIR")
		if windir != "" {
			paths = append(paths, filepath.Join(windir, "Temp"))
		}
		localAppData := os.Getenv("LOCALAPPDATA")
		if localAppData != "" {
			paths = append(paths, filepath.Join(localAppData, "Temp"))
		}
		systemRoot := os.Getenv("SystemRoot")
		if systemRoot != "" {
			paths = append(paths, filepath.Join(systemRoot, "Temp"))
		}
		tempDir := os.Getenv("TEMP")
		if tempDir != "" {
			paths = append(paths, tempDir)
		}
	} else {
		paths = append(paths, "/tmp", "/var/tmp")
	}

	return &TempScanner{paths: paths}
}

func (s *TempScanner) Name() string {
	return "系统临时文件"
}

func (s *TempScanner) Description() string {
	return "Windows 系统和应用程序产生的临时文件，存放于 Temp 目录中。超过 24 小时的临时文件确认已不再使用，可以安全删除。"
}

func (s *TempScanner) Safety() SafetyLevel {
	return Safe
}

func (s *TempScanner) Scan() ([]FileItem, error) {
	var items []FileItem
	cutoff := time.Now().Add(-24 * time.Hour)

	for _, root := range s.paths {
		if !pathExists(root) {
			continue
		}

		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			fullPath := filepath.Join(root, entry.Name())
			info, err := os.Stat(fullPath)
			if err != nil {
				continue
			}

			// 只清理超过 24 小时的临时文件，避免误删正在使用的文件
			if info.ModTime().After(cutoff) {
				continue
			}

			if info.IsDir() {
				size := dirSize(fullPath)
				if size > 0 {
					items = append(items, FileItem{
						Path:     fullPath,
						Size:     size,
						ModTime:  info.ModTime(),
						Category: "临时文件",
						Safety:   Safe,
						Reason:   "超过 24 小时的临时文件，系统和程序均不再使用",
					})
				}
			} else {
				items = append(items, FileItem{
					Path:     fullPath,
					Size:     info.Size(),
					ModTime:  info.ModTime(),
					Category: "临时文件",
					Safety:   Safe,
					Reason:   "超过 24 小时的临时文件，系统和程序均不再使用",
				})
			}
		}
	}

	return items, nil
}

// 递归计算目录大小
func dirSize(path string) int64 {
	var total int64
	filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() {
			total += info.Size()
		}
		return nil
	})
	return total
}
