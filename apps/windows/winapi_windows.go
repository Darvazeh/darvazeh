//go:build windows

package main

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	kernel32         = windows.NewLazySystemDLL("kernel32.dll")
	openClipboard    = user32.NewProc("OpenClipboard")
	closeClipboard   = user32.NewProc("CloseClipboard")
	getClipboardData = user32.NewProc("GetClipboardData")
	messageBoxW      = user32.NewProc("MessageBoxW")
	globalLock       = kernel32.NewProc("GlobalLock")
	globalUnlock     = kernel32.NewProc("GlobalUnlock")
	globalAlloc      = kernel32.NewProc("GlobalAlloc")
	globalFree       = kernel32.NewProc("GlobalFree")
	emptyClipboard   = user32.NewProc("EmptyClipboard")
	setClipboardData = user32.NewProc("SetClipboardData")
)

const cfUnicodeText = 13

// clipboardText returns the text on the clipboard, or "".
func clipboardText() string {
	if r, _, _ := openClipboard.Call(0); r == 0 {
		return ""
	}
	defer closeClipboard.Call()
	h, _, _ := getClipboardData.Call(cfUnicodeText)
	if h == 0 {
		return ""
	}
	p, _, _ := globalLock.Call(h)
	if p == 0 {
		return ""
	}
	defer globalUnlock.Call(h)
	// p is a pointer the clipboard owns while it is locked.
	return windows.UTF16PtrToString(*(**uint16)(unsafe.Pointer(&p)))
}

// setClipboardText puts text on the clipboard.
func setClipboardText(text string) error {
	u, err := windows.UTF16FromString(text)
	if err != nil {
		return err
	}
	if r, _, err := openClipboard.Call(0); r == 0 {
		return err
	}
	defer closeClipboard.Call()
	emptyClipboard.Call()
	const gmemMoveable = 0x0002
	size := uintptr(len(u) * 2)
	h, _, err := globalAlloc.Call(gmemMoveable, size)
	if h == 0 {
		return err
	}
	p, _, err := globalLock.Call(h)
	if p == 0 {
		globalFree.Call(h)
		return err
	}
	dst := unsafe.Slice(*(**uint16)(unsafe.Pointer(&p)), len(u))
	copy(dst, u)
	globalUnlock.Call(h)
	if r, _, err := setClipboardData.Call(cfUnicodeText, h); r == 0 {
		globalFree.Call(h)
		return err
	}
	return nil // the clipboard owns h now
}

const (
	mbOK          = 0x0
	mbIconInfo    = 0x40
	mbIconWarning = 0x30
	mbRTLReading  = 0x2000
	mbRight       = 0x80000
	mbTopMost     = 0x40000
)

// message shows a small right-to-left message box.
func message(text string, warning bool) {
	flags := uintptr(mbOK | mbRTLReading | mbRight | mbTopMost | mbIconInfo)
	if warning {
		flags = mbOK | mbRTLReading | mbRight | mbTopMost | mbIconWarning
	}
	t, _ := windows.UTF16PtrFromString(text)
	c, _ := windows.UTF16PtrFromString("دروازه")
	_, _, _ = messageBoxW.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), flags)
}

// openURL opens a web page in the default browser.
func openURL(u string) {
	_ = windows.ShellExecute(0, windows.StringToUTF16Ptr("open"), windows.StringToUTF16Ptr(u), nil, nil, windows.SW_SHOWNORMAL)
}

// singleInstance holds a named mutex for the life of the process and reports
// whether this is the only Darvazeh tray running for this user.
func singleInstance() bool {
	name, _ := windows.UTF16PtrFromString(`Local\Darvazeh.Tray`)
	_, err := windows.CreateMutex(nil, false, name)
	return !errors.Is(err, windows.ERROR_ALREADY_EXISTS)
}

const showEventName = `Local\Darvazeh.Show`

// askRunningToShow tells the Darvazeh that is already running to open its
// window, for example when the user starts it again from the Start menu.
func askRunningToShow() bool {
	name, _ := windows.UTF16PtrFromString(showEventName)
	h, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, name)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	return windows.SetEvent(h) == nil
}

// waitForShowRequests calls show each time another start asks for the window.
func waitForShowRequests(show func()) {
	name, _ := windows.UTF16PtrFromString(showEventName)
	h, err := windows.CreateEvent(nil, 0, 0, name) // auto-reset
	if err != nil {
		return
	}
	for {
		if ev, err := windows.WaitForSingleObject(h, windows.INFINITE); err != nil || ev != windows.WAIT_OBJECT_0 {
			return
		}
		show()
	}
}
