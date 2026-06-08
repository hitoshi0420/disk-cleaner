package scanner

import (
	"os"
	"path/filepath"
	"runtime"
)

// 回收站扫描器 — 用户已确认要删除的文件
type RecycleScanner struct{}

func NewRecycleScanner() *RecycleScanner {
	return &RecycleScanner{}
}

func (s *RecycleScanner) Name() string {
	return "回收站"
}

func (s *RecycleScanner) Description() string {
	return "回收站中的文件是用户此前已确认删除的数据。清空回收站仅永久移除这些早已被用户放弃的文件。"
}

func (s *RecycleScanner) Safety() SafetyLevel {
	return Safe
}

func (s *RecycleScanner) Scan() ([]FileItem, error) {
	var items []FileItem

	if runtime.GOOS != "windows" {
		return items, nil
	}

	// Windows 回收站路径：每个盘符下都有 $Recycle.Bin
	drives := []string{"C:", "D:", "E:", "F:", "G:", "H:"}

	for _, drive := range drives {
		recycleBin := filepath.Join(drive+"\\", "$Recycle.Bin")
		if !pathExists(recycleBin) {
			continue
		}

		entries, err := os.ReadDir(recycleBin)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			// 跳过系统 SID 目录自身和桌面.ini
			if entry.Name() == "S-1-5-18" || entry.Name() == "desktop.ini" {
				continue
			}

			fullPath := filepath.Join(recycleBin, entry.Name())

			if entry.IsDir() {
				size := dirSize(fullPath)
				if size > 0 {
					items = append(items, FileItem{
						Path:     fullPath,
						Size:     size,
						Category: "回收站",
						Safety:   Safe,
						Reason:   "已由用户确认删除，存放于回收站中等待永久清理",
					})
				}
			} else {
				info, err := os.Stat(fullPath)
				if err != nil {
					continue
				}
				items = append(items, FileItem{
					Path:     fullPath,
					Size:     info.Size(),
					Category: "回收站",
					Safety:   Safe,
					Reason:   "已由用户确认删除，存放于回收站中等待永久清理",
				})
			}
		}
	}

	return items, nil
}
