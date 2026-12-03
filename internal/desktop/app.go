package desktop

import (
	"context"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"worklog/assets"
	"worklog/internal/update"
	"worklog/internal/workspace"
)

type application struct {
	work     *workspace.Workspace
	updates  *update.Updater
	ctx      context.Context
	cancel   context.CancelFunc
	window   *mygo.Window
	quitting bool
	logo     *ui.Bitmap

	snapshot workspace.Snapshot
	project  *workspace.Project
	entries  []string
	entry    string
	order    *collate.Collator
	search   string
	filters  [3]bool
	theme    string

	body           string
	savedBody      string
	saveAt         time.Time
	saveFailed     bool
	saveMessage    string
	notice         string
	editor         ui.Handle
	selectionStart int
	selectionEnd   int
	pendingEdit    *editorEdit
	preview        *markdown.Options
	viewMode       int
	sidebarWidth   float32
	editorPercent  float32

	dialog       dialogState
	updateOpen   bool
	updateStatus update.Status
	checking     bool
	installing   bool
	installed    bool
}

func newApplication(work *workspace.Workspace, updates *update.Updater) (*application, error) {
	snapshot, err := work.Snapshot()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	logo, _ := ui.DecodeBitmap(assets.Icon)
	return &application{
		work: work, updates: updates, ctx: ctx, cancel: cancel, logo: logo,
		snapshot: snapshot, theme: work.Theme(), filters: [3]bool{true, true, true},
		order:        collate.New(language.SimplifiedChinese, collate.Numeric),
		sidebarWidth: 258, editorPercent: 50, saveMessage: "准备就绪",
		updateStatus: update.Status{Current: update.Version},
	}, nil
}

// Run owns the native event loop. Workspace and updater lifetimes stay with main.
func Run(work *workspace.Workspace, updates *update.Updater) error {
	app, err := newApplication(work, updates)
	if err != nil {
		return err
	}
	defer app.cancel()
	mygo.App.SetName("工作手记")
	mygo.App.SetVersion(update.Version)
	mygo.App.SetLocale("zh-CN")
	mygo.Theme.SetSource(mygo.ThemeSource(app.theme))
	mygo.App.OnBeforeQuit(app.beforeQuit)
	mygo.App.OnQuitCanceled(func() { app.quitting = false })
	mygo.App.WhenReady(app.openWindow)
	return mygo.App.Run()
}

func (app *application) openWindow() {
	app.window = mygo.NewWindow(mygo.WindowOptions{
		Title: "工作手记 · Worklog", Width: 1280, Height: 820,
		Content: ui.View(app.view),
	})
	if err := app.window.SetIcon(assets.Icon); err != nil {
		app.notice = "设置窗口图标失败：" + err.Error()
	}
	app.window.OnClose(func(event *mygo.CloseEvent) {
		if !app.quitting {
			event.PreventDefault()
			mygo.App.Quit()
		}
	})
	app.createTray()
	app.checkUpdates(false)
}

func (app *application) createTray() {
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: "打开工作手记", Click: func(*mygo.MenuItem, *mygo.Window) { app.showWindow() }},
		mygo.Separator(),
		{Label: "彻底退出", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
	})
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID: "worklog", Icon: assets.Icon, ToolTip: "工作手记 · Worklog", Menu: menu,
	})
	if err != nil {
		app.notice = "系统托盘不可用：" + err.Error()
		return
	}
	tray.OnClick(app.showWindow)
	mygo.App.OnQuit(tray.Destroy)
}

func (app *application) showWindow() {
	app.window.Show()
	app.window.Focus()
}

func (app *application) beforeQuit(event *mygo.QuitEvent) {
	if app.installing && !app.installed && !event.SessionEnding {
		event.PreventDefault()
		return
	}
	if err := app.save(); err != nil {
		app.window.Update(func() { app.report(err) })
		event.PreventDefault()
		app.showWindow()
		return
	}
	app.quitting = true
}

func (app *application) report(err error) {
	app.notice = err.Error()
}
