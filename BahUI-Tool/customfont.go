package main

import (
	"errors"
	"log"
	"os"
	"path/filepath"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/win"
	"github.com/rodrigocfd/windigo/x/cosh"
	"github.com/rodrigocfd/windigo/x/winsh"

	"bahui/internal/files"
	"bahui/internal/fontguard"
)

// customFontPath is where a font the user picks is kept: custom/custom.ttf.
func (w *mainWindow) customFontPath() string {
	return filepath.Join(filepath.Dir(w.src), "custom.ttf")
}

func (w *mainWindow) hasCustomFont() bool {
	st, err := os.Stat(w.customFontPath())
	return err == nil && st.Mode().IsRegular()
}

// fontSource is the font the watcher copies into the game.
func (w *mainWindow) fontSource() string {
	if w.chkCustom.IsChecked() && w.hasCustomFont() {
		return w.customFontPath()
	}
	return w.src
}

// refreshCustomFont greys out "Use custom font" when there is no custom.ttf
// and shows which font is in use, or msg when it is not empty.
func (w *mainWindow) refreshCustomFont(msg string) {
	has := w.hasCustomFont()
	w.chkCustom.Hwnd().EnableWindow(has)
	if !has && w.chkCustom.IsChecked() {
		w.chkCustom.SetCheck(false)
	}
	if msg == "" {
		switch {
		case !has:
			msg = "No custom font chosen."
		case w.saved.CustomFontName != "":
			msg = "Font: " + w.saved.CustomFontName
		default:
			msg = "Font: custom.ttf"
		}
	}
	w.setText(w.lblCustom, msg)
	// Repaint the label so its grey or cream follows the new state.
	if err := w.ttlCustom.Hwnd().InvalidateRect(nil, true); err != nil {
		log.Printf("repaint: %v", err)
	}
}

// pickFont lets the user choose a .ttf, copies it to custom/custom.ttf and
// switches the guard to it.
func (w *mainWindow) pickFont() {
	path, ok := w.openFontDialog()
	if !ok {
		return
	}
	if err := fontguard.CheckTrueType(path); err != nil {
		log.Printf("custom font %s: %v", path, err)
		msg := "Could not read that font."
		if errors.Is(err, fontguard.ErrNotTrueType) {
			msg = "Only TrueType (.ttf) fonts are supported."
		}
		w.refreshCustomFont(msg)
		return
	}
	if err := files.CopyFile(path, w.customFontPath()); err != nil {
		log.Printf("custom font: %v", err)
		w.refreshCustomFont("Could not copy the font: " + err.Error())
		return
	}
	log.Printf("custom font: copied %s to %s", path, w.customFontPath())
	w.saved.CustomFontName = filepath.Base(path)
	w.saved.UseCustomFont = true
	w.save()
	w.refreshCustomFont("")
	w.chkCustom.SetCheck(true)
	w.restartWatcher()
}

// openFontDialog shows the system's Open dialog for .ttf files.
func (w *mainWindow) openFontDialog() (string, bool) {
	rel := win.NewOleReleaser()
	defer rel.Release()

	var fod *winsh.IFileOpenDialog
	if err := win.CoCreateInstance(rel, &cosh.CLSID_FileOpenDialog, nil, co.CLSCTX_INPROC_SERVER, &fod); err != nil {
		log.Printf("open dialog: %v", err)
		return "", false
	}
	opts, err := fod.GetOptions()
	if err != nil {
		log.Printf("open dialog: %v", err)
		return "", false
	}
	if err = fod.SetOptions(opts | cosh.FOS_FORCEFILESYSTEM | cosh.FOS_FILEMUSTEXIST); err != nil {
		log.Printf("open dialog: %v", err)
	}
	if err = fod.SetTitle("Choose a TrueType font"); err != nil {
		log.Printf("open dialog: %v", err)
	}
	if err = fod.SetFileTypes([]winsh.COMDLG_FILTERSPEC{{Name: "TrueType fonts (*.ttf)", Spec: "*.ttf"}}); err != nil {
		log.Printf("open dialog: %v", err)
	}
	ok, err := fod.Show(w.wnd.Hwnd())
	if err != nil || !ok {
		if err != nil {
			log.Printf("open dialog: %v", err)
		}
		return "", false
	}
	item, err := fod.GetResult(rel)
	if err != nil {
		log.Printf("open dialog: %v", err)
		return "", false
	}
	path, err := item.GetDisplayName(cosh.SIGDN_FILESYSPATH)
	if err != nil {
		log.Printf("open dialog: %v", err)
		return "", false
	}
	return path, true
}
