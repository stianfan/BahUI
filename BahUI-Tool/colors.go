package main

import (
	"log"
	"unsafe"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/win"
	"golang.org/x/sys/windows"
)

var (
	colBlack = win.RGB(0, 0, 0)
	colCream = win.RGB(0xef, 0xe3, 0xc4) // titles
	colTan   = win.RGB(0xb5, 0xa6, 0x85) // explanations and status
	colGrey  = win.RGB(0x5e, 0x58, 0x4b) // titles of options that are not available
)

// blackBrush is the system's stock black brush, which is never freed.
func blackBrush() win.HBRUSH {
	h, err := win.GetStockObject(co.STOCK_BLACK_BRUSH)
	if err != nil {
		log.Printf("black brush: %v", err)
		return 0
	}
	return win.HBRUSH(h)
}

// darkTitleBar asks Windows 10 (20H1) and later to draw the title bar dark.
func darkTitleBar(hwnd win.HWND) {
	on := int32(1)
	if err := windows.DwmSetWindowAttribute(windows.HWND(hwnd), windows.DWMWA_USE_IMMERSIVE_DARK_MODE,
		unsafe.Pointer(&on), uint32(unsafe.Sizeof(on))); err != nil { //nolint:gosec // DwmSetWindowAttribute reads the BOOL at this pointer
		log.Printf("dark title bar: %v", err)
	}
}
