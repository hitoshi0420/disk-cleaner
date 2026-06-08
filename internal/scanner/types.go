package scanner

import (
	"fmt"
	"os"
	"time"
)

// 安全等级
type SafetyLevel int

const (
	Safe    SafetyLevel = iota // 确认无用，可放心删除
	Caution                    // 大概率无用，建议清理
)

func (s SafetyLevel) String() string {
	switch s {
	case Safe:
		return "🟢 安全"
	case Caution:
		return "🟡 建议清理"
	default:
		return "未知"
	}
}

func (s SafetyLevel) Label() string {
	switch s {
	case Safe:
		return "安全"
	case Caution:
		return "建议"
	default:
		return "未知"
	}
}

// 文件扫描结果
type FileItem struct {
	Path        string
	Size        int64
	ModTime     time.Time
	Category    string      // 分类名
	Safety      SafetyLevel // 安全等级
	Reason      string      // 为什么可以删除的说明
}

// 扫描器接口
type Scanner interface {
	Name() string
	Description() string // 该扫描器的用途说明
	Safety() SafetyLevel
	Scan() ([]FileItem, error)
}

// 格式化字节数
func FormatSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}

// 判断路径是否存在
func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
