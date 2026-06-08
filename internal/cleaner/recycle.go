package cleaner

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

// Windows SHFileOperationW 相关常量
const (
	FO_DELETE          uint32 = 0x0003
	FOF_ALLOWUNDO      uint16 = 0x0040
	FOF_NOCONFIRMATION uint16 = 0x0010
	FOF_NOERRORUI      uint16 = 0x0400
	FOF_SILENT         uint16 = 0x0004
)

// SHFILEOPSTRUCTW Windows 文件操作结构体
type shFileOpStructW struct {
	hwnd                  uintptr
	wFunc                 uint32
	pFrom                 *uint16
	pTo                   *uint16
	fFlags                uint16
	fAnyOperationsAborted int32
	hNameMappings         uintptr
	lpszProgressTitle     *uint16
}

// moveToRecycleBin 使用 Windows Shell API 将文件/目录移至回收站
func moveToRecycleBin(path string) error {
	// 确认路径存在
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	// 将路径转换为双 null 终止的 UTF-16 字符串（SHFileOperationW 要求）
	pathWide, err := syscall.UTF16FromString(path)
	if err != nil {
		return fmt.Errorf("路径转换失败: %w", err)
	}

	// 确保双 null 终止
	if len(pathWide) > 0 && pathWide[len(pathWide)-1] != 0 {
		pathWide = append(pathWide, 0)
	}
	pathWide = append(pathWide, 0)

	fos := shFileOpStructW{
		wFunc:  FO_DELETE,
		pFrom:  &pathWide[0],
		fFlags: FOF_ALLOWUNDO | FOF_NOCONFIRMATION | FOF_NOERRORUI | FOF_SILENT,
	}

	shell32 := syscall.NewLazyDLL("shell32.dll")
	proc := shell32.NewProc("SHFileOperationW")

	ret, _, _ := proc.Call(uintptr(unsafe.Pointer(&fos)))
	if ret != 0 {
		return fmt.Errorf("移至回收站失败 (错误码: %d): %s", ret, path)
	}

	return nil
}
