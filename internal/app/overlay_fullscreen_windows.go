//go:build windows

package app

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var overlayShell32 = windows.NewLazySystemDLL("shell32.dll")
var overlayUser32 = windows.NewLazySystemDLL("user32.dll")
var overlayQueryNotificationState = overlayShell32.NewProc("SHQueryUserNotificationState")
var overlayGetForegroundWindow = overlayUser32.NewProc("GetForegroundWindow")
var overlayGetWindowThreadProcessID = overlayUser32.NewProc("GetWindowThreadProcessId")

// overlayFullscreenState 判断前台是否处于独占 D3D 全屏，并说明前台是不是
// 小玉自己。点到浮窗后前台会变成浮窗，此时要沿用上一次的判断，黄条才不会
// 一点就消失。
func overlayFullscreenState() (fullscreen bool, own bool) {
	hwnd, _, _ := overlayGetForegroundWindow.Call()
	if hwnd != 0 {
		var pid uint32
		overlayGetWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid == windows.GetCurrentProcessId() {
			own = true
		}
	}
	var state uint32
	ret, _, _ := overlayQueryNotificationState.Call(uintptr(unsafe.Pointer(&state)))
	if ret != 0 {
		return false, own
	}
	const qunsRunningD3DFullScreen = 3
	return state == qunsRunningD3DFullScreen, own
}
