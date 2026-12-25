// Package wintray shows a notification area icon using the Win32 API directly.
package wintray

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	wmNull          = 0x0000
	wmDestroy       = 0x0002
	wmClose         = 0x0010
	wmLButtonUp     = 0x0202
	wmLButtonDblClk = 0x0203
	wmRButtonUp     = 0x0205
	wmTray          = 0x8000 + 1

	nimAdd    = 0
	nimDelete = 2

	nifMessage = 0x1
	nifIcon    = 0x2
	nifTip     = 0x4

	menuOpen = 1
	menuQuit = 2
)

var (
	user32  = windows.NewLazySystemDLL("user32.dll")
	shell32 = windows.NewLazySystemDLL("shell32.dll")

	registerClass       = user32.NewProc("RegisterClassExW")
	createWindow        = user32.NewProc("CreateWindowExW")
	destroyWindow       = user32.NewProc("DestroyWindow")
	defWindowProc       = user32.NewProc("DefWindowProcW")
	getMessage          = user32.NewProc("GetMessageW")
	translateMessage    = user32.NewProc("TranslateMessage")
	dispatchMessage     = user32.NewProc("DispatchMessageW")
	postMessage         = user32.NewProc("PostMessageW")
	postQuitMessage     = user32.NewProc("PostQuitMessage")
	registerMessage     = user32.NewProc("RegisterWindowMessageW")
	createPopupMenu     = user32.NewProc("CreatePopupMenu")
	appendMenu          = user32.NewProc("AppendMenuW")
	trackPopupMenu      = user32.NewProc("TrackPopupMenu")
	destroyMenu         = user32.NewProc("DestroyMenu")
	getCursorPos        = user32.NewProc("GetCursorPos")
	setForegroundWindow = user32.NewProc("SetForegroundWindow")
	loadImage           = user32.NewProc("LoadImageW")
	loadIcon            = user32.NewProc("LoadIconW")
	getSystemMetrics    = user32.NewProc("GetSystemMetrics")
	notifyIcon          = shell32.NewProc("Shell_NotifyIconW")
)

type windowClass struct {
	size, style                        uint32
	wndProc                            uintptr
	classExtra, windowExtra            int32
	instance, icon, cursor, background uintptr
	menuName, className                *uint16
	smallIcon                          uintptr
}

type point struct{ x, y int32 }

type message struct {
	window         uintptr
	id             uint32
	wParam, lParam uintptr
	time           uint32
	point          point
	private        uint32
}

type iconData struct {
	size                uint32
	window              uintptr
	id, flags, callback uint32
	icon                uintptr
	tip                 [128]uint16
	state, stateMask    uint32
	info                [256]uint16
	version             uint32
	infoTitle           [64]uint16
	infoFlags           uint32
	guid                windows.GUID
	balloonIcon         uintptr
}

type Tray struct {
	window uintptr
	done   chan struct{}
}

// Start adds the icon. onShow and onQuit are called from the tray's own thread.
func Start(iconPath, tooltip string, onShow, onQuit func()) (*Tray, error) {
	tray := &Tray{done: make(chan struct{})}
	ready := make(chan error, 1)

	go tray.run(iconPath, tooltip, onShow, onQuit, ready)

	if err := <-ready; err != nil {
		return nil, err
	}

	return tray, nil
}

// Close removes the icon and waits for the tray thread to finish.
func (t *Tray) Close() {
	postMessage.Call(t.window, wmClose, 0, 0)
	<-t.done
}

func (t *Tray) run(iconPath, tooltip string, onShow, onQuit func(), ready chan<- error) {
	// A window and its message loop must stay on one OS thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(t.done)

	data := iconData{id: 1, flags: nifMessage | nifIcon | nifTip, callback: wmTray, icon: loadTrayIcon(iconPath)}
	data.size = uint32(unsafe.Sizeof(data))
	copy(data.tip[:len(data.tip)-1], windows.StringToUTF16(tooltip))

	// Sent to every window when Explorer restarts, which drops all tray icons.
	taskbarName, _ := windows.UTF16PtrFromString("TaskbarCreated")
	taskbarCreated, _, _ := registerMessage.Call(uintptr(unsafe.Pointer(taskbarName)))

	wndProc := func(window, id, wParam, lParam uintptr) uintptr {
		switch {
		case id == wmTray:
			switch lParam & 0xffff {
			case wmLButtonUp, wmLButtonDblClk:
				onShow()
			case wmRButtonUp:
				showMenu(window, onShow, onQuit)
			}
			return 0
		case id == wmClose:
			destroyWindow.Call(window)
			return 0
		case id == wmDestroy:
			notifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&data)))
			postQuitMessage.Call(0)
			return 0
		case id == taskbarCreated:
			notifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&data)))
			return 0
		}
		result, _, _ := defWindowProc.Call(window, id, wParam, lParam)
		return result
	}

	className, _ := windows.UTF16PtrFromString("TheLoaderTray")
	class := windowClass{wndProc: syscall.NewCallback(wndProc), className: className}
	class.size = uint32(unsafe.Sizeof(class))

	if atom, _, err := registerClass.Call(uintptr(unsafe.Pointer(&class))); atom == 0 {
		ready <- fmt.Errorf("register tray window class: %w", err)
		return
	}

	window, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(className)), 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	if window == 0 {
		ready <- fmt.Errorf("create tray window: %w", err)
		return
	}

	t.window = window
	data.window = window

	if added, _, err := notifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&data))); added == 0 {
		destroyWindow.Call(window)
		ready <- fmt.Errorf("add tray icon: %w", err)
		return
	}

	ready <- nil

	var msg message
	for {
		result, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(result) <= 0 {
			return
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		dispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func loadTrayIcon(path string) uintptr {
	const imageIcon, loadFromFile, smallWidth, smallHeight, applicationIcon = 1, 0x10, 49, 50, 32512

	width, _, _ := getSystemMetrics.Call(smallWidth)
	height, _, _ := getSystemMetrics.Call(smallHeight)

	if name, err := windows.UTF16PtrFromString(path); err == nil {
		if icon, _, _ := loadImage.Call(0, uintptr(unsafe.Pointer(name)), imageIcon, width, height, loadFromFile); icon != 0 {
			return icon
		}
	}

	icon, _, _ := loadIcon.Call(0, applicationIcon)
	return icon
}

func showMenu(window uintptr, onShow, onQuit func()) {
	const returnCommand, noNotify, rightButton = 0x100, 0x80, 0x2

	menu, _, _ := createPopupMenu.Call()
	if menu == 0 {
		return
	}
	defer destroyMenu.Call(menu)

	appendItem := func(id uintptr, text string) {
		if label, err := windows.UTF16PtrFromString(text); err == nil {
			appendMenu.Call(menu, 0, id, uintptr(unsafe.Pointer(label)))
		}
	}
	appendItem(menuOpen, "Open The Loader")
	appendItem(menuQuit, "Quit")

	var cursor point
	getCursorPos.Call(uintptr(unsafe.Pointer(&cursor)))

	// Without this the menu stays open when the user clicks elsewhere.
	setForegroundWindow.Call(window)
	choice, _, _ := trackPopupMenu.Call(menu, returnCommand|noNotify|rightButton, uintptr(cursor.x), uintptr(cursor.y), 0, window, 0)
	postMessage.Call(window, wmNull, 0, 0)

	switch choice {
	case menuOpen:
		onShow()
	case menuQuit:
		onQuit()
	}
}
