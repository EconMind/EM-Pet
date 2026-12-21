package main

import (
	"golang.org/x/sys/windows"
	"unsafe"
)

func openWebsite(raw string) {
	u := site(raw)
	if u == "" {
		return
	}
	path, e := windows.UTF16PtrFromString(u)
	if e != nil {
		return
	}
	windows.ShellExecute(0, nil, path, nil, nil, windows.SW_SHOWNORMAL)
}
func clipboard() string {
	ui := windows.NewLazySystemDLL("user32.dll")
	kernel := windows.NewLazySystemDLL("kernel32.dll")
	ok, _, _ := ui.NewProc("OpenClipboard").Call(0)
	if ok == 0 {
		return ""
	}
	defer ui.NewProc("CloseClipboard").Call()
	handle, _, _ := ui.NewProc("GetClipboardData").Call(13)
	if handle == 0 {
		return ""
	}
	ptr, _, _ := kernel.NewProc("GlobalLock").Call(handle)
	if ptr == 0 {
		return ""
	}
	defer kernel.NewProc("GlobalUnlock").Call(handle)
	var buf [512]uint16
	kernel.NewProc("lstrcpynW").Call(uintptr(unsafe.Pointer(&buf[0])), ptr, uintptr(len(buf)))
	return windows.UTF16ToString(buf[:])
}
