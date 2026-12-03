package desktop

import (
	"fmt"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"worklog/internal/workspace"
)

func (app *application) view(c *ui.Context) {
	theme := c.Theme()
	if app.theme == "light" {
		theme = ui.LightTheme().WithPreferences(c.Preferences())
	} else if app.theme == "dark" {
		theme = ui.DarkTheme().WithPreferences(c.Preferences())
	}
	theme = theme.WithAccent(ui.Hex("#2d8a63"))
	ui.Themed(c, theme).Fill().Children(func() {
		app.topbar(c)
		if app.notice != "" {
			app.noticeView(c)
		}
		ui.Split(c, &app.sidebarWidth,
			func() { app.sidebar(c) },
			func() { app.projectView(c) },
		).Grow(1).FillWidth().Disabled(app.installing)
		app.footer(c)
		app.dialogView(c)
		app.updateDialog(c)
	})
	if !app.installing {
		c.OnShortcut(ui.Cmd, ui.KeyS, func() {
			if err := app.save(); err != nil {
				app.report(err)
			}
		})
	}
	app.autosave(c)
}

func (app *application) topbar(c *ui.Context) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Padding(14, 22).
		BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border).Children(func() {
		ui.Image(c, app.logo).Size(32, 32)
		ui.Text(c, "工作手记").FontSize(18).Bold()
		caption(c, "WORKLOG").Grow(1)
		caption(c, time.Now().Format("2006 年 1 月 2 日"))
		ui.Button(c, "设置").Disabled(app.installing).OnClick(app.openSettings)
		iconButton(c, "quit", "彻底退出", powerIcon).Disabled(app.installing).OnClick(mygo.App.Quit)
	})
}

func (app *application) noticeView(c *ui.Context) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Padding(10, 22).
		Background(c.Theme().Surface).Children(func() {
		ui.Text(c, app.notice).TextColor(c.Theme().Danger).FontSize(12).Grow(1)
		iconButton(c, "dismiss-notice", "关闭提示", closeIcon).OnClick(func() { app.notice = "" })
	})
}

func (app *application) sidebar(c *ui.Context) {
	ui.Column(c).Fill().Padding(16, 12).Gap(12).Background(c.Theme().Surface).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Icon(c, folderIcon).Size(17, 17).TextColor(c.Theme().TextMuted)
			ui.Text(c, "我的项目").Bold().Grow(1)
			caption(c, fmt.Sprint(len(app.snapshot.Projects)))
			iconButton(c, "new-project", "新建项目", plusIcon).OnClick(app.openCreateProject)
		})
		ui.SearchField(c.Key("project-search"), &app.search).
			Placeholder("查找项目…").Label("查找项目").FillWidth()
		ui.Row(c).Wrap().Gap(6).Children(func() {
			for index, status := range statuses {
				ui.Checkbox(c.Key(status), &app.filters[index], status).FontSize(11).
					TextColor(statusColor(status)).Label("筛选 " + status)
			}
		})
		projects := app.visibleProjects()
		ui.Scroll(c.Key("project-list")).Grow(1).FillWidth().Gap(5).Children(func() {
			for _, project := range projects {
				app.projectRow(c, project)
			}
			if len(projects) == 0 {
				caption(c, "没有符合条件的项目").Padding(16, 6)
			}
		})
		if len(app.snapshot.Warnings) > 0 {
			ui.Button(c, fmt.Sprintf("%d 个项目读取失败", len(app.snapshot.Warnings))).
				TextColor(c.Theme().Danger).FillWidth().OnClick(func() {
				app.dialog = dialogState{open: true, kind: "warnings"}
			})
		}
		ui.Button(c, "删除当前项目").FillWidth().Disabled(app.project == nil).
			OnClick(func() { app.dialog = dialogState{open: true, kind: "delete-project"} })
		ui.Column(c).FillWidth().Gap(5).Padding(10, 4, 0, 4).Children(func() {
			caption(c, "本地工作目录")
			ui.Text(c, app.snapshot.Directory).FontSize(11).SingleLine().Ellipsis("…").
				Tooltip(app.snapshot.Directory).TextColor(c.Theme().TextMuted)
		})
	})
}

func (app *application) projectRow(c *ui.Context, project workspace.Summary) {
	background := ui.Transparent
	if app.project != nil && app.project.ID == project.ID {
		background = c.Theme().Selection
	}
	ui.Button(c.Key(project.ID), "").Label(project.Name).FillWidth().Padding(11, 10).
		Justify(ui.Start).Gap(9).Background(background).
		OnClick(func() { app.selectProject(project.ID) }).Children(func() {
		ui.Icon(c, folderIcon).Size(17, 17).TextColor(c.Theme().TextMuted)
		ui.Column(c).Grow(1).Gap(4).Children(func() {
			ui.Text(c, project.Name).FontSize(13).SingleLine().Ellipsis("…")
			caption(c, fmt.Sprintf("%d 条进度 · %s", project.EntryCount, project.UpdatedAt.Local().Format("01-02")))
		})
		ui.Box(c).Size(8, 8).Radius(4).Background(statusColor(project.Status)).Label(project.Status)
	})
}

func (app *application) welcome(c *ui.Context) {
	ui.Column(c).Fill().Center().Gap(18).Padding(32).Children(func() {
		ui.Image(c, app.logo).Size(70, 70)
		ui.Text(c, "记录每一步进展").FontSize(30).Bold()
		ui.Text(c, "从左侧打开一个项目，或为今天的新工作建立记录。").TextColor(c.Theme().TextMuted)
		ui.PrimaryButton(c, "新建项目").Padding(10, 22).OnClick(app.openCreateProject)
	})
}

func (app *application) footer(c *ui.Context) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Padding(7, 18).
		BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border).Children(func() {
		ui.Box(c).Size(6, 6).Radius(3).Background(statusColor("Doing"))
		caption(c, "本地运行")
		label := caption(c, app.saveMessage).Grow(1)
		if app.saveFailed {
			label.TextColor(c.Theme().Danger)
		}
		text := "软件更新"
		if app.checking {
			text = "检查中…"
		} else if app.updateStatus.Available {
			text = "发现 " + app.updateStatus.Latest
		} else if app.updateStatus.Error != "" {
			text = "检查失败"
		}
		ui.Button(c.Key("software-update"), text).Label("软件更新").FontSize(11).
			OnClick(func() { app.updateOpen = true })
	})
}

func caption(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text).FontSize(11).TextColor(c.Theme().TextMuted)
}

func statusColor(status string) ui.Color {
	switch status {
	case "Doing":
		return ui.Hex("#409d76")
	case "Done":
		return ui.Hex("#d5677e")
	default:
		return ui.Hex("#8b929e")
	}
}
