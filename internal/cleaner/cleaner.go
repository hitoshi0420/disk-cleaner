package cleaner

import (
	"disk-cleaner/internal/scanner"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// 清理模式
type CleanMode int

const (
	ModeRecycle  CleanMode = iota // 移至回收站（默认）
	ModeDirect                    // 直接永久删除
)

// 清理统计
type Stats struct {
	TotalFiles   int
	TotalSize    int64
	CleanedFiles int
	CleanedSize  int64
	FailedFiles  int
	Mode         CleanMode
}

// CleanFiles 清理文件列表
func CleanFiles(items []scanner.FileItem, mode CleanMode) (*Stats, error) {
	stats := &Stats{
		TotalFiles: len(items),
		Mode:       mode,
	}

	for _, item := range items {
		stats.TotalSize += item.Size
	}

	for i := range items {
		var err error
		if mode == ModeRecycle {
			err = moveToRecycleBin(items[i].Path)
		} else {
			err = removePath(items[i].Path)
		}

		if err != nil {
			stats.FailedFiles++
			continue
		}
		stats.CleanedFiles++
		stats.CleanedSize += items[i].Size
	}

	return stats, nil
}

// 直接删除文件或目录（不进回收站）
func removePath(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	if info.IsDir() {
		return removeDir(path)
	}
	return os.Remove(path)
}

func removeDir(path string) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		fullPath := filepath.Join(path, entry.Name())
		if entry.IsDir() {
			if err := removeDir(fullPath); err != nil {
				return err
			}
		} else {
			if err := os.Remove(fullPath); err != nil {
				return err
			}
		}
	}
	return os.Remove(path)
}

// GenerateReport 生成清理报告
func GenerateReport(stats *Stats) string {
	now := time.Now().Format("2006-01-02 15:04:05")

	modeText := "移至回收站"
	if stats.Mode == ModeDirect {
		modeText = "永久删除"
	}

	report := fmt.Sprintf(`========================================
       磁盘清理报告
       生成时间: %s
========================================

清理模式: %s

扫描文件总数: %d
可清理空间: %s

实际清理文件: %d
已释放空间: %s
失败数量: %d
`, now,
		modeText,
		stats.TotalFiles,
		scanner.FormatSize(stats.TotalSize),
		stats.CleanedFiles,
		scanner.FormatSize(stats.CleanedSize),
		stats.FailedFiles,
	)
	return report
}
