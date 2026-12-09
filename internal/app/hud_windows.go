//go:build windows

package app

import (
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var hudUser32 = windows.NewLazySystemDLL("user32.dll")
var hudEnumWindows = hudUser32.NewProc("EnumWindows")
var hudGetWindowThreadProcessID = hudUser32.NewProc("GetWindowThreadProcessId")
var hudIsWindowVisible = hudUser32.NewProc("IsWindowVisible")
var hudGetWindowTextW = hudUser32.NewProc("GetWindowTextW")
var hudMonitorFromWindow = hudUser32.NewProc("MonitorFromWindow")

// gameProcessID 找 AzurPromilia 的主进程；游戏没开返回 0。
func gameProcessID() uint32 {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return 0
	}
	defer windows.CloseHandle(snapshot)
	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		name := windows.UTF16ToString(entry.ExeFile[:])
		if strings.EqualFold(name, "AzurPromilia.exe") {
			return entry.ProcessID
		}
	}
	return 0
}

// gameMonitorHandle 返回游戏主窗口所在显示器的 HMONITOR，供 HUD 在 DIP
// 坐标系里找到对应的工作区；找不到窗口时返回 0。
func gameMonitorHandle(pid uint32) uintptr {
	if pid == 0 {
		return 0
	}
	hwnd := gameWindow(pid)
	if hwnd == 0 {
		return 0
	}
	const monitorDefaultToNearest = 2
	monitor, _, _ := hudMonitorFromWindow.Call(hwnd, monitorDefaultToNearest)
	return monitor
}

func gameWindow(pid uint32) uintptr {
	var fallback uintptr
	var titleMatch uintptr
	callback := windows.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		var windowPID uint32
		hudGetWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&windowPID)))
		if windowPID != pid {
			return 1
		}
		visible, _, _ := hudIsWindowVisible.Call(hwnd)
		if visible == 0 {
			return 1
		}
		var buf [256]uint16
		hudGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		title := windows.UTF16ToString(buf[:])
		if title == "" {
			return 1
		}
		if fallback == 0 {
			fallback = hwnd
		}
		if strings.Contains(title, "AzurPromilia") {
			titleMatch = hwnd
			return 0
		}
		return 1
	})
	hudEnumWindows.Call(callback, 0)
	if titleMatch != 0 {
		return titleMatch
	}
	return fallback
}
