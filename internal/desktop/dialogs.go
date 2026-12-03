package desktop

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type dialogState struct {
	open      bool
	kind      string
	name      string
	status    string
	directory string
	error     string
}

func (app *application) openCreateProject() {
	app.dialog = dialogState{open: true, kind: "create-project", status: "Doing"}
}

func (app *application) openSettings() {
	app.dialog = dialogState{open: true, kind: "settings", directory: app.snapshot.Directory}
}

func (app *application) dialogView(c *ui.Context) {
	if !app.dialog.open {
		return
	}
	if app.dialog.kind == "delete-project" || app.dialog.kind == "delete-entry" {
		app.deleteConfirmation(c)
		return
	}
	ui.DialogBase(c.Key(app.dialog.kind), &app.dialog.open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, 0.4))
		panel.Width(480).Padding(24).Gap(18).Radius(12).Background(c.Theme().Background).Children(func() {
			switch app.dialog.kind {
			case "create-project":
				app.projectForm(c)
			case "rename-entry":
				app.renameForm(c)
			case "settings":
				app.settingsForm(c)
			case "warnings":
				app.warningList(c)
			}
			if app.dialog.error != "" {
				ui.Text(c, app.dialog.error).FontSize(12).TextColor(c.Theme().Danger).FillWidth()
			}
		})
	})
}

func (app *application) projectForm(c *ui.Context) {
	ui.Text(c, "新建项目").FontSize(20).Bold()
	ui.TextInput(c, &app.dialog.name).Label("项目名称").Placeholder("项目名称").FillWidth().AutoFocus()
	ui.Select(c, &app.dialog.status, statuses).Label("初始状态").FillWidth()
	ui.Row(c).FillWidth().Justify(ui.End).Gap(10).Children(func() {
		ui.Button(c, "取消").OnClick(func() { app.dialog.open = false })
		ui.PrimaryButton(c, "创建项目").OnClick(func() {
			app.submitDialog(func() error { return app.createProject(app.dialog.name, app.dialog.status) })
		})
	})
}

func (app *application) renameForm(c *ui.Context) {
	ui.Text(c, "重命名进度记录").FontSize(20).Bold()
	ui.TextInput(c, &app.dialog.name).Label("记录名称").FillWidth().AutoFocus()
	ui.Row(c).FillWidth().Justify(ui.End).Gap(10).Children(func() {
		ui.Button(c, "取消").OnClick(func() { app.dialog.open = false })
		ui.PrimaryButton(c, "保存名称").OnClick(func() {
			app.submitDialog(func() error { return app.renameEntry(app.dialog.name) })
		})
	})
}

func (app *application) submitDialog(action func() error) {
	if app.saveThen(action) {
		app.dialog.open = false
	} else {
		app.dialog.error = app.notice
		app.notice = ""
	}
}

func (app *application) deleteConfirmation(c *ui.Context) {
	title := "删除这条进度记录？"
	message := fmt.Sprintf("将删除「%s」的名称、正文和时间记录，项目中的图片会保留。", app.entryName(app.entry))
	action := app.deleteEntry
	if app.dialog.kind == "delete-project" {
		title = "删除整个项目？"
		message = fmt.Sprintf("将删除「%s」及其所有进度记录和图片，此操作无法撤销。", app.project.Name)
		action = app.deleteProject
	}
	if app.dialog.error != "" {
		message += "\n\n" + app.dialog.error
	}
	choice := ui.AlertDialogWith(c, &app.dialog.open, title, message,
		ui.AlertButton{Label: "取消"}, ui.AlertButton{Label: "确认删除", Destructive: true})
	if choice == 1 && !app.saveThen(action) {
		app.dialog.open = true
		app.dialog.error = app.notice
		app.notice = ""
	}
}

func (app *application) settingsForm(c *ui.Context) {
	ui.Text(c, "设置").FontSize(20).Bold()
	ui.Text(c, "界面主题").Bold().FontSize(13)
	themes := []string{"light", "dark", "system"}
	selected := slices.Index(themes, app.theme)
	ui.Segmented(c, &selected, "日间", "夜间", "跟随系统").Label("界面主题").FillWidth().
		OnChange(func() {
			theme := themes[selected]
			if err := app.work.SetTheme(theme); err != nil {
				app.dialog.error = err.Error()
				return
			}
			app.theme = theme
			mygo.Theme.SetSource(mygo.ThemeSource(theme))
		})
	ui.Text(c, "本地工作目录").Bold().FontSize(13)
	ui.TextInput(c, &app.dialog.directory).Label("工作目录路径").FillWidth()
	ui.Button(c, "浏览文件夹…").OnClick(app.chooseDirectory)
	ui.Text(c, "切换后读取所选目录中的项目，原目录的记录和图片保留在原位。").
		FillWidth().FontSize(12).TextColor(c.Theme().TextMuted)
	ui.Row(c).FillWidth().Justify(ui.End).Gap(10).Children(func() {
		ui.Button(c, "关闭").OnClick(func() { app.dialog.open = false })
		ui.PrimaryButton(c, "应用目录").OnClick(func() {
			app.submitDialog(func() error { return app.switchDirectory(app.dialog.directory) })
		})
	})
}

func (app *application) chooseDirectory() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: app.window, Title: "选择工作目录", Directory: true, DefaultPath: app.dialog.directory,
	})
	if err != nil {
		app.dialog.error = err.Error()
	} else if len(paths) > 0 {
		app.dialog.directory = paths[0]
	}
}

func (app *application) warningList(c *ui.Context) {
	ui.Text(c, "项目读取提示").FontSize(20).Bold()
	ui.Scroll(c).FillWidth().Height(260).Gap(12).Children(func() {
		for _, warning := range app.snapshot.Warnings {
			ui.Text(c, warning).FillWidth().FontSize(12)
		}
	})
	ui.Button(c, "关闭").OnClick(func() { app.dialog.open = false })
}
