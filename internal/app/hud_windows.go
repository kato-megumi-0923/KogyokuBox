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
var hudGetWindowLongPtrW = hudUser32.NewProc("GetWindowLongPtrW")
var hudSetWindowLongPtrW = hudUser32.NewProc("SetWindowLongPtrW")
var hudSetWindowPos = hudUser32.NewProc("SetWindowPos")
var hudDwmapi = windows.NewLazySystemDLL("dwmapi.dll")
var hudDwmSetWindowAttribute = hudDwmapi.NewProc("DwmSetWindowAttribute")

// styleHUDWindow 去掉系统给无边框窗口画的浅色描边，避免胶囊外再出现一圈框。
func styleHUDWindow(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	// Frameless 窗口仍可能带着 WS_DLGFRAME / WS_EX_WINDOWEDGE，系统会给它
	// 画一圈浅色边。HUD 自己画圆角胶囊，不需要任何非客户区边框。
	const (
		gwlStyle                    = 0xFFFFFFF0
		gwlExStyle                  = 0xFFFFFFEC
		wsBorder                    = 0x00800000
		wsDlgFrame                  = 0x00400000
		wsCaption                   = 0x00C00000
		wsThickFrame                = 0x00040000
		wsExWindowEdge              = 0x00000100
		wsExClientEdge              = 0x00000200
		swpNoSize                   = 0x0001
		swpNoMove                   = 0x0002
		swpNoZOrder                 = 0x0004
		swpNoActivate               = 0x0010
		swpFrameChanged             = 0x0020
		dwmwaNCRenderingPolicy      = 2
		dwmwaBorderColor            = 34
		dwmwaWindowCornerPreference = 33
		dwmwaColorNone              = 0xFFFFFFFE
		dwmNCRPDisabled             = 2
		dwmWindowCornerRound        = 2
	)
	if style, _, _ := hudGetWindowLongPtrW.Call(hwnd, gwlStyle); style != 0 {
		style &^= wsBorder | wsDlgFrame | wsCaption | wsThickFrame
		_, _, _ = hudSetWindowLongPtrW.Call(hwnd, gwlStyle, style)
	}
	if ex, _, _ := hudGetWindowLongPtrW.Call(hwnd, gwlExStyle); ex != 0 {
		ex &^= wsExWindowEdge | wsExClientEdge
		_, _, _ = hudSetWindowLongPtrW.Call(hwnd, gwlExStyle, ex)
	}
	_, _, _ = hudSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, swpNoSize|swpNoMove|swpNoZOrder|swpNoActivate|swpFrameChanged)

	policy := int32(dwmNCRPDisabled)
	_, _, _ = hudDwmSetWindowAttribute.Call(hwnd, dwmwaNCRenderingPolicy, uintptr(unsafe.Pointer(&policy)), unsafe.Sizeof(policy))
	color := uint32(dwmwaColorNone)
	_, _, _ = hudDwmSetWindowAttribute.Call(hwnd, dwmwaBorderColor, uintptr(unsafe.Pointer(&color)), unsafe.Sizeof(color))
	corner := int32(dwmWindowCornerRound)
	_, _, _ = hudDwmSetWindowAttribute.Call(hwnd, dwmwaWindowCornerPreference, uintptr(unsafe.Pointer(&corner)), unsafe.Sizeof(corner))
}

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
