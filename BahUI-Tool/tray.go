package main

import (
	"log"
	"unsafe"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
	"github.com/rodrigocfd/windigo/x/cosh"
	"github.com/rodrigocfd/windigo/x/winsh"
	"golang.org/x/sys/windows"
)

const (
	trayMsg = co.WM_APP + 1 // the tray icon's mouse events
	trayUID = 1

	cmdOpen = 1
	cmdLog  = 2
	cmdQuit = 3
)

var procAppendMenu = windows.NewLazySystemDLL("user32.dll").NewProc("AppendMenuW")

// trayIcon is the notification-area icon with Open / Open log / Quit.
type trayIcon struct {
	w   *mainWindow
	nid winsh.NOTIFYICONDATA
}

func newTrayIcon(w *mainWindow) *trayIcon {
	t := &trayIcon{w: w}
	t.nid.SetCbSize()
	t.nid.HWnd = w.wnd.Hwnd()
	t.nid.UID = trayUID
	t.nid.UFlags = cosh.NIF_ICON | cosh.NIF_MESSAGE | cosh.NIF_TIP
	t.nid.UCallbackMessage = trayMsg
	t.nid.HIcon = smallIcon()
	t.nid.SetSzTip(appTitle)
	if err := winsh.Shell_NotifyIcon(cosh.NIM_ADD, &t.nid); err != nil {
		log.Printf("tray: %v", err)
	}

	return t
}

// onTrayMessages handles the tray icon's clicks; call it before the window exists.
func onTrayMessages(w *mainWindow) {
	w.wnd.On().Wm(trayMsg, func(p ui.Wm) uintptr {
		mouse := uint32(p.LParam & 0xFFFF) //nolint:gosec // the low word of lParam is the mouse message
		switch mouse {
		case uint32(co.WM_LBUTTONUP):
			w.show()
		case uint32(co.WM_RBUTTONUP):
			w.tray.showMenu()
		}
		return 0
	})
}

// smallIcon loads the app icon at the tray's size.
func smallIcon() win.HICON {
	hInst, err := win.GetModuleHandle("")
	if err != nil {
		log.Printf("tray icon: %v", err)
		return 0
	}
	size := int(win.GetSystemMetrics(co.SM_CXSMICON))
	h, err := hInst.LoadImage(win.ResIdInt(iconID), co.IMAGE_ICON, size, size, co.LR_DEFAULTCOLOR)
	if err != nil {
		log.Printf("tray icon: %v", err)
		return 0
	}
	return win.HICON(h)
}

func (t *trayIcon) showMenu() {
	menu, err := win.CreatePopupMenu()
	if err != nil {
		log.Printf("tray menu: %v", err)
		return
	}
	defer func() {
		if dErr := menu.DestroyMenu(); dErr != nil {
			log.Printf("tray menu: %v", dErr)
		}
	}()
	appendItem(menu, cmdOpen, "Open "+appTitle)
	appendItem(menu, cmdLog, "Open log")
	appendItem(menu, 0, "") // separator
	appendItem(menu, cmdQuit, "Quit")

	pt, err := win.GetCursorPos()
	if err != nil {
		log.Printf("tray menu: %v", err)
		return
	}
	hwnd := t.w.wnd.Hwnd()
	hwnd.SetForegroundWindow() // so the menu closes when clicking elsewhere
	cmd, err := menu.TrackPopupMenu(co.TPM_RETURNCMD|co.TPM_RIGHTBUTTON, int(pt.X), int(pt.Y), hwnd)
	if err != nil {
		log.Printf("tray menu: %v", err)
		return
	}
	switch cmd {
	case cmdOpen:
		t.w.show()
	case cmdLog:
		openInNotepad(t.w.logPath)
	case cmdQuit:
		t.w.quit()
	}
}

// appendItem adds a menu item, or a separator when text is empty.
func appendItem(menu win.HMENU, id uintptr, text string) {
	const mfString, mfSeparator = 0x0, 0x800
	var r uintptr
	var err error
	if text == "" {
		r, _, err = procAppendMenu.Call(uintptr(menu), mfSeparator, 0, 0)
	} else {
		p, convErr := windows.UTF16PtrFromString(text)
		if convErr != nil {
			log.Printf("tray menu: %v", convErr)
			return
		}
		r, _, err = procAppendMenu.Call(uintptr(menu), mfString, id, uintptr(unsafe.Pointer(p))) //nolint:gosec // AppendMenuW takes the UTF-16 text pointer; p stays alive for the call
	}
	if r == 0 {
		log.Printf("tray menu: %v", err)
	}
}

func (t *trayIcon) remove() {
	if t == nil {
		return
	}
	if err := winsh.Shell_NotifyIcon(cosh.NIM_DELETE, &t.nid); err != nil {
		log.Printf("tray: %v", err)
	}
}
