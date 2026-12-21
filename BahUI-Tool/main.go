// Command bahui is Bah UI Tool: a small Windows app that keeps a custom
// nameplate font in place after the game launcher patches it, and switches
// between optional UI files.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/win"
	"golang.org/x/sys/windows"

	"bahui/internal/settings"
)

const (
	appTitle    = "Bah UI Tool"
	windowClass = "BahUIToolWindow"
	mutexName   = `Local\BahUITool`
	iconID      = 1 // RT_GROUP_ICON #1 in winres/winres.json
)

func main() {
	runtime.LockOSThread() // Win32 windows belong to the thread that made them
	if err := run(); err != nil {
		log.Printf("app: %v", err)
		os.Exit(1)
	}
}

func run() error {
	release, first, err := singleInstance()
	if err != nil {
		return err
	}
	if !first {
		showExisting()
		return nil
	}
	defer release()

	// COM, for the Open dialog of the font picker.
	if _, err = win.CoInitializeEx(co.COINIT_APARTMENTTHREADED | co.COINIT_DISABLE_OLE1DDE); err != nil {
		return fmt.Errorf("initializing COM: %w", err)
	}
	defer win.CoUninitialize()

	exeDir := baseDir()
	src := flag.String("src", filepath.Join(exeDir, "custom", "minionpro-bold.ttf"), "custom font to restore from")
	dst := flag.String("dst", filepath.Join(exeDir, "fonts", "minionpro-bold.ttf"), "font file to guard")
	hidden := flag.Bool("hidden", false, "start in the tray without showing the window")
	flag.Parse()

	settingsPath, err := settings.Path()
	if err != nil {
		return err
	}
	logPath := filepath.Join(filepath.Dir(settingsPath), "bahui.log")
	closeLog := setupLog(logPath)
	defer closeLog()

	st, err := settings.Load(settingsPath)
	if err != nil {
		log.Printf("settings: %v (using defaults)", err)
	}

	w := newMainWindow(*src, *dst, settingsPath, logPath, st, *hidden)
	w.wnd.RunAsMain()
	w.stopWatcher()
	log.Printf("stopped")
	return nil
}

// singleInstance takes a named mutex; first is false when another copy holds it.
func singleInstance() (release func(), first bool, err error) {
	name, err := windows.UTF16PtrFromString(mutexName)
	if err != nil {
		return nil, false, fmt.Errorf("mutex name: %w", err)
	}
	h, err := windows.CreateMutex(nil, false, name)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		if closeErr := windows.CloseHandle(h); closeErr != nil {
			log.Printf("closing mutex: %v", closeErr)
		}
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("creating mutex: %w", err)
	}
	return func() {
		if err := windows.CloseHandle(h); err != nil {
			log.Printf("closing mutex: %v", err)
		}
	}, true, nil
}

// showExisting brings the running copy's window to the front.
func showExisting() {
	hwnd, ok := win.FindWindow(win.ClassNameStr(windowClass), "")
	if !ok {
		return
	}
	hwnd.ShowWindow(co.SW_SHOW)
	hwnd.ShowWindow(co.SW_RESTORE)
	hwnd.SetForegroundWindow()
}

// setupLog sends the log to logPath as well as stderr, and returns its closer.
func setupLog(logPath string) func() {
	log.SetFlags(log.Ldate | log.Ltime)
	if err := os.MkdirAll(filepath.Dir(logPath), 0o750); err != nil {
		log.Printf("log dir: %v", err)
		return func() {}
	}
	f, err := os.OpenFile(logPath, //nolint:gosec // our own log path in the user config dir
		os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		log.Printf("log file: %v", err)
		return func() {}
	}
	// File first: a windowless exe has no valid stderr, which would stop MultiWriter.
	log.SetOutput(io.MultiWriter(f, os.Stderr))
	return func() {
		if err := f.Close(); err != nil {
			log.Printf("closing log: %v", err)
		}
	}
}

func openInNotepad(path string) {
	if err := exec.CommandContext(context.Background(), "notepad.exe", path).Start(); err != nil { //nolint:gosec // opens our own log file; notepad outlives the click, so no caller context
		log.Printf("opening log: %v", err)
	}
}

// baseDir is the directory of the executable, or the working dir under
// `go run`, whose builds live in the temp folder.
func baseDir() string {
	wd, err := os.Getwd()
	if err != nil {
		wd = "."
	}
	exe, err := os.Executable()
	if err != nil {
		return wd
	}
	dir := filepath.Dir(exe)
	if strings.HasPrefix(strings.ToLower(dir), strings.ToLower(os.TempDir())) {
		return wd
	}
	return dir
}
