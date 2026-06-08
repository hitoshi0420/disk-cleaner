package scanner

import (
	"os"
	"path/filepath"
	"runtime"
)

// 浏览器缓存扫描器 — 缓存删除后浏览器会自动重建
type BrowserScanner struct{}

func NewBrowserScanner() *BrowserScanner {
	return &BrowserScanner{}
}

func (s *BrowserScanner) Name() string {
	return "浏览器缓存"
}

func (s *BrowserScanner) Description() string {
	return "Chrome/Edge/Firefox/Brave 等浏览器的网页缓存文件。删除后浏览器会自动重建，不影响书签、密码和历史记录。"
}

func (s *BrowserScanner) Safety() SafetyLevel {
	return Safe
}

type browserCachePath struct {
	Name string
	Path string
}

func (s *BrowserScanner) Scan() ([]FileItem, error) {
	var items []FileItem
	caches := s.getCachePaths()

	for _, c := range caches {
		if !pathExists(c.Path) {
			continue
		}
		size := dirSize(c.Path)
		if size > 0 {
			items = append(items, FileItem{
				Path:     c.Path,
				Size:     size,
				Category: "浏览器缓存 (" + c.Name + ")",
				Safety:   Safe,
				Reason:   c.Name + " 缓存文件，浏览器会自动重建，不影响书签和密码",
			})
		}
	}

	return items, nil
}

func (s *BrowserScanner) getCachePaths() []browserCachePath {
	if runtime.GOOS != "windows" {
		return nil
	}

	local := os.Getenv("LOCALAPPDATA")
	roaming := os.Getenv("APPDATA")

	var paths []browserCachePath

	// Chrome Cache
	chromeCache := filepath.Join(local, "Google", "Chrome", "User Data", "Default", "Cache", "Cache_Data")
	paths = append(paths, browserCachePath{Name: "Chrome", Path: chromeCache})

	// Chrome Code Cache (编译后的 JS 缓存)
	chromeCode := filepath.Join(local, "Google", "Chrome", "User Data", "Default", "Code Cache")
	paths = append(paths, browserCachePath{Name: "Chrome代码缓存", Path: chromeCode})

	// Edge Cache
	edgeCache := filepath.Join(local, "Microsoft", "Edge", "User Data", "Default", "Cache", "Cache_Data")
	paths = append(paths, browserCachePath{Name: "Edge", Path: edgeCache})

	edgeCode := filepath.Join(local, "Microsoft", "Edge", "User Data", "Default", "Code Cache")
	paths = append(paths, browserCachePath{Name: "Edge代码缓存", Path: edgeCode})

	// Firefox
	profilesDir := filepath.Join(roaming, "Mozilla", "Firefox", "Profiles")
	if pathExists(profilesDir) {
		entries, err := os.ReadDir(profilesDir)
		if err == nil {
			for _, entry := range entries {
				if entry.IsDir() {
					cachePath := filepath.Join(profilesDir, entry.Name(), "cache2")
					if pathExists(cachePath) {
						paths = append(paths, browserCachePath{Name: "Firefox", Path: cachePath})
					}
				}
			}
		}
	}

	// Brave
	braveCache := filepath.Join(local, "BraveSoftware", "Brave-Browser", "User Data", "Default", "Cache", "Cache_Data")
	paths = append(paths, browserCachePath{Name: "Brave", Path: braveCache})

	return paths
}
