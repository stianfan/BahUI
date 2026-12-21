package main

import (
	"context"
	"log"
	"path/filepath"
	"time"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"

	"bahui/internal/files"
	"bahui/internal/fontguard"
	"bahui/internal/settings"
)

// quiverSizes are the folders of custom/options/quivers, in radio order.
var quiverSizes = []struct{ dir, label string }{
	{"box", "Box"},
	{"hor", "Horizontal"},
	{"ver", "Vertical"},
}

type mainWindow struct {
	wnd *ui.Main

	chkFont    *ui.CheckBox
	lblFont    *ui.Static // watcher status
	chkCustom  *ui.CheckBox
	ttlCustom  *ui.Static // "Use custom font", grey while there is no custom.ttf
	lblCustom  *ui.Static // which font was picked, or why a pick failed
	chkBars    *ui.CheckBox
	lblBars    *ui.Static // bars copy error
	chkCombat  *ui.CheckBox
	lblCombat  *ui.Static // combat copy error
	radQuiver  *ui.RadioGroup
	lblQuiver  *ui.Static   // quiver copy error
	titles     []*ui.Static // drawn in cream; other labels in a dimmer tan
	tray       *trayIcon
	src, dst   string
	logPath    string
	settings   string // settings file path
	saved      settings.Settings
	cancel     context.CancelFunc
	watcherEnd chan struct{}
}

func newMainWindow(src, dst, settingsPath, logPath string, st settings.Settings, hidden bool) *mainWindow {
	show := co.SW_SHOW
	if hidden {
		show = co.SW_HIDE
	}
	wnd := ui.NewMain(ui.OptsMain().
		Title(appTitle).
		ClassName(windowClass).
		ClassIconId(iconID).
		ClassBrush(blackBrush()).
		Size(ui.Dpi(380, 362)).
		Style(co.WS_CAPTION | co.WS_SYSMENU | co.WS_MINIMIZEBOX | co.WS_CLIPCHILDREN | co.WS_BORDER | co.WS_VISIBLE).
		Center(true).
		CmdShow(show))

	w := &mainWindow{wnd: wnd, src: src, dst: dst, logPath: logPath, settings: settingsPath, saved: st}

	const indent, width = 34, 330
	label := func(text string, y int) *ui.Static {
		return ui.NewStatic(wnd, ui.OptsStatic().Text(text).Position(ui.Dpi(indent, y)).Size(ui.Dpi(width, 16)))
	}
	// Themed check boxes and radio buttons ignore text colors, so they get no
	// text of their own: a clickable cream label beside each one stands in.
	title := func(text string, x, y, cx int, click func()) {
		s := ui.NewStatic(wnd, ui.OptsStatic().Text(text).Position(ui.Dpi(x, y)).Size(ui.Dpi(cx, 18)).CtrlStyle(co.SS_LEFT|co.SS_NOTIFY))
		w.titles = append(w.titles, s)
		if click != nil {
			s.On().StnClicked(click)
		}
	}
	boxW, boxH := ui.Dpi(16, 18)

	w.chkFont = ui.NewCheckBox(wnd, ui.OptsCheckBox().Position(ui.Dpi(14, 14)).Size(boxW, boxH).State(checkState(st.FontReplace)))
	title("Replace Nameplate Font", indent, 15, 300, func() { w.chkFont.SetCheckAndTrigger(!w.chkFont.IsChecked()) })
	label("Bah UI Tool needs to be running when launching the game.", 36)

	const sub = indent + 20 // the custom font row sits under the font option
	w.chkCustom = ui.NewCheckBox(wnd, ui.OptsCheckBox().Position(ui.Dpi(indent, 60)).Size(boxW, boxH).State(checkState(st.UseCustomFont)))
	title("Use custom font", sub, 61, 160, func() {
		if w.hasCustomFont() {
			w.chkCustom.SetCheckAndTrigger(!w.chkCustom.IsChecked())
		}
	})
	w.ttlCustom = w.titles[len(w.titles)-1]
	btnPick := ui.NewButton(wnd, ui.OptsButton().Text("Choose font…").Position(ui.Dpi(250, 56)).Width(ui.DpiX(110)).Height(ui.DpiY(26)))
	btnPick.On().BnClicked(w.pickFont)
	w.lblCustom = ui.NewStatic(wnd, ui.OptsStatic().Position(ui.Dpi(sub, 82)).Size(ui.Dpi(width-20, 16)))
	w.lblFont = label("", 102)

	w.chkBars = ui.NewCheckBox(wnd, ui.OptsCheckBox().Position(ui.Dpi(14, 136)).Size(boxW, boxH).State(checkState(st.ShowFullBars)))
	title("Show Full Bars", indent, 137, 300, func() { w.chkBars.SetCheckAndTrigger(!w.chkBars.IsChecked()) })
	label("Does not hide bars when full.", 158)
	w.lblBars = label("", 178)

	w.chkCombat = ui.NewCheckBox(wnd, ui.OptsCheckBox().Position(ui.Dpi(14, 202)).Size(boxW, boxH).State(checkState(st.ShowCombatIcon)))
	title("Show Combat Status", indent, 203, 300, func() { w.chkCombat.SetCheckAndTrigger(!w.chkCombat.IsChecked()) })
	label("Shows an icon when in combat.", 224)
	w.lblCombat = label("", 244)

	title("Quiver Layout", 14, 278, 200, nil)
	cur := quiverIndex(st.QuiverSize)
	radios := make([]*ui.VarOptsRadioButton, len(quiverSizes))
	x := indent
	for i, q := range quiverSizes {
		radios[i] = ui.OptsRadioButton().Position(ui.Dpi(x, 300)).Size(boxW, boxH).Selected(i == cur)
		idx := i
		title(q.label, x+20, 301, 72, func() { w.radQuiver.Get(idx).SelectAndTrigger() })
		x += 100
	}
	w.radQuiver = ui.NewRadioGroup(wnd, radios...)
	w.lblQuiver = label("", 324)

	w.events()
	return w
}

func checkState(on bool) co.BST {
	if on {
		return co.BST_CHECKED
	}
	return co.BST_UNCHECKED
}

func quiverIndex(dir string) int {
	for i, q := range quiverSizes {
		if q.dir == dir {
			return i
		}
	}
	return 0
}

func (w *mainWindow) events() {
	onTrayMessages(w)
	w.wnd.On().WmCreate(func(_ ui.WmCreate) int {
		darkTitleBar(w.wnd.Hwnd())
		w.tray = newTrayIcon(w)
		w.refreshCustomFont("")
		if w.saved.FontReplace {
			w.startWatcher()
		} else {
			w.setText(w.lblFont, "Off")
		}
		return 0
	})

	// Black behind every label, check box and radio button; titles in cream.
	w.wnd.On().WmCtlColorStatic(func(p ui.WmCtlColor) win.HBRUSH {
		color := colTan
		if p.HwndControl() == w.ttlCustom.Hwnd() && !w.hasCustomFont() {
			color = colGrey
		} else {
			for _, s := range w.titles {
				if s.Hwnd() == p.HwndControl() {
					color = colCream
					break
				}
			}
		}
		hdc := p.Hdc()
		if _, err := hdc.SetTextColor(color); err != nil {
			log.Printf("text color: %v", err)
		}
		if _, err := hdc.SetBkColor(colBlack); err != nil {
			log.Printf("background color: %v", err)
		}
		return blackBrush()
	})

	// Closing the window hides it to the tray; Quit in the tray exits.
	w.wnd.On().WmClose(func() { w.wnd.Hwnd().ShowWindow(co.SW_HIDE) })

	w.chkFont.On().BnClicked(func() {
		on := w.chkFont.IsChecked()
		if on {
			w.startWatcher()
		} else {
			w.stopWatcher()
			w.setText(w.lblFont, "Off")
		}
		w.saved.FontReplace = on
		w.save()
	})

	w.chkCustom.On().BnClicked(func() {
		w.saved.UseCustomFont = w.chkCustom.IsChecked()
		w.save()
		w.restartWatcher()
	})

	w.chkBars.On().BnClicked(func() {
		full := w.chkBars.IsChecked()
		variant := "min"
		if full {
			variant = "full"
		}
		w.copyOption("bars", variant, w.lblBars)
		w.saved.ShowFullBars = full
		w.save()
	})

	w.chkCombat.On().BnClicked(func() {
		on := w.chkCombat.IsChecked()
		variant := "noicon"
		if on {
			variant = "icon"
		}
		w.copyOption("combat", variant, w.lblCombat)
		w.saved.ShowCombatIcon = on
		w.save()
	})

	w.radQuiver.On().BnClicked(func(r *ui.RadioButton) {
		for i := range quiverSizes {
			if w.radQuiver.Get(i) == r {
				w.copyOption("quivers", quiverSizes[i].dir, w.lblQuiver)
				w.saved.QuiverSize = quiverSizes[i].dir
				w.save()
				return
			}
		}
	})
}

// show brings the window back from the tray.
func (w *mainWindow) show() {
	h := w.wnd.Hwnd()
	h.ShowWindow(co.SW_SHOW)
	h.ShowWindow(co.SW_RESTORE)
	h.SetForegroundWindow()
}

// quit stops the watcher, removes the tray icon and closes the window,
// which ends the message loop.
func (w *mainWindow) quit() {
	w.stopWatcher()
	w.tray.remove()
	if err := w.wnd.Hwnd().DestroyWindow(); err != nil {
		log.Printf("closing window: %v", err)
	}
}

func (w *mainWindow) setText(s *ui.Static, text string) {
	if err := s.Hwnd().SetWindowText(text); err != nil {
		log.Printf("label: %v", err)
	}
}

// copyOption copies custom/options/<group>/<variant> into custom/ and
// shows any error in status.
func (w *mainWindow) copyOption(group, variant string, status *ui.Static) {
	customDir := filepath.Dir(w.src)
	n, err := files.CopyDir(filepath.Join(customDir, "options", group, variant), customDir)
	if err != nil {
		log.Printf("%s: %v", group, err)
		w.setText(status, "Could not copy "+group+": "+err.Error())
		return
	}
	log.Printf("%s: copied %d %s files into %s", group, n, variant, customDir)
	w.setText(status, "")
}

func (w *mainWindow) save() {
	if err := settings.Save(w.settings, w.saved); err != nil {
		log.Printf("settings: %v", err)
	}
}

func (w *mainWindow) startWatcher() {
	if w.cancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	end := make(chan struct{})
	w.cancel, w.watcherEnd = cancel, end
	w.setText(w.lblFont, "Watching for changes")
	src := w.fontSource()
	log.Printf("font replace on: guarding %s (source: %s)", w.dst, src)
	go func() {
		defer close(end)
		fontguard.Run(ctx, src, w.dst, time.Second, nil, w.onEvent)
	}()
}

// restartWatcher picks up a new font source if the watcher is running.
func (w *mainWindow) restartWatcher() {
	if w.cancel == nil {
		return
	}
	w.stopWatcher()
	w.startWatcher()
}

// stopWatcher stops the watcher and waits for it to finish.
func (w *mainWindow) stopWatcher() {
	if w.cancel == nil {
		return
	}
	w.cancel()
	<-w.watcherEnd
	w.cancel, w.watcherEnd = nil, nil
	log.Printf("font replace off")
}

// onEvent runs on the watcher goroutine.
func (w *mainWindow) onEvent(e fontguard.Event) {
	now := time.Now().Format("15:04:05")
	msg := "Restored at " + now
	if e.Err != nil {
		log.Printf("error: %v", e.Err)
		msg = "Error at " + now + ": " + e.Err.Error()
	} else {
		log.Printf("restored %s", w.dst)
	}
	// UiThread blocks until the UI thread runs it, and stopWatcher blocks the
	// UI thread until the watcher ends, so post from a goroutine of its own.
	// It ends once the UI thread handles it, or at once if the window is gone.
	go w.wnd.UiThread(func() {
		if w.chkFont.IsChecked() {
			w.setText(w.lblFont, msg)
		}
	})
}
