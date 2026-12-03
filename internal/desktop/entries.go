package desktop

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

func (app *application) projectView(c *ui.Context) {
	if app.project == nil {
		app.welcome(c)
		return
	}
	ui.Column(c).Fill().Padding(22).Gap(16).Children(func() {
		caption(c, "我的项目 / "+app.project.Name)
		app.projectHeader(c)
		if len(app.entries) == 0 {
			ui.Column(c).FillWidth().Grow(1).Center().Gap(14).Children(func() {
				ui.Text(c, "从今天的进度开始").FontSize(22).Bold()
				caption(c, "记录完成的工作，也记下接下来的计划。")
				ui.PrimaryButton(c, "添加第一条进度").OnClick(app.addEntry)
			})
			return
		}
		ui.Row(c).FillWidth().Grow(1).Gap(14).Children(func() {
			app.entryList(c)
			app.editorPanel(c)
		})
	})
}

func (app *application) projectHeader(c *ui.Context) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(16).Wrap().Children(func() {
		ui.Column(c).Grow(1).Gap(8).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(14).Wrap().Children(func() {
				ui.Text(c, app.project.Name).FontSize(25).Bold()
				app.statusPicker(c)
			})
			caption(c, fmt.Sprintf("%d 条进度记录 · 最近编辑于 %s", len(app.entries), entryTime(app.project.UpdatedAt)))
		})
		ui.PrimaryButton(c, "＋ 新增进度").Label("新增进度").OnClick(app.addEntry)
	})
}

func (app *application) statusPicker(c *ui.Context) {
	status := app.project.Status
	ui.Row(c).AlignItems(ui.Center).Gap(7).Children(func() {
		ui.Box(c).Size(7, 7).Radius(4).Background(statusColor(status))
		ui.PopoverMenuButton(c.Key("project-status"), status, func(menu *ui.Menu) {
			for index, option := range statuses {
				item := menu.Item(option).Checked(option == status).Content(func(content ui.MenuItemContent) {
					ui.Row(content.Context).AlignItems(ui.Center).Gap(10).Children(func() {
						ui.Box(content.Context).Size(7, 7).Radius(4).Background(statusColor(option))
						ui.Text(content.Context, option).Bold()
						ui.Text(content.Context, []string{"进行中", "已完成", "待处理"}[index]).
							FontSize(12).TextColor(content.Muted)
					})
				})
				if item.Chosen() {
					app.changeStatus(option)
				}
			}
		}).Label("项目状态").Radius(8)
	})
}

func (app *application) entryList(c *ui.Context) {
	ui.Column(c).Width(205).FillHeight().Gap(10).Padding(12, 10).
		Background(c.Theme().Surface).Radius(10).Children(func() {
		ui.Row(c).FillWidth().Children(func() {
			ui.Text(c, "进度记录").FontSize(12).Bold().Grow(1)
			caption(c, fmt.Sprintf("%02d", len(app.entries)))
		})
		ui.Scroll(c.Key("entry-list")).FillWidth().Grow(1).Gap(6).Children(func() {
			for _, key := range app.entries {
				app.entryRow(c, key)
			}
		})
	})
}

func (app *application) entryRow(c *ui.Context, key string) {
	background := ui.Transparent
	if key == app.entry {
		background = c.Theme().Selection
	}
	name := app.entryName(key)
	metadata := app.project.EntryMetadata[key]
	ui.Button(c.Key(key), "").Label("进度记录："+name).Tooltip(name).FillWidth().Padding(12, 10).
		Background(background).Justify(ui.Start).OnClick(func() { app.selectEntry(key) }).Children(func() {
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Text(c, name).FontSize(13).Bold()
			caption(c, "创建："+entryTime(metadata.CreatedAt))
			caption(c, "修改："+entryTime(metadata.UpdatedAt))
			excerpt, _, _ := strings.Cut(strings.TrimSpace(app.project.Entries[key]), "\n")
			if excerpt == "" {
				excerpt = "还没有内容"
			}
			caption(c, strings.TrimLeft(excerpt, "# ")).SingleLine().Ellipsis("…")
		})
	})
}

func (app *application) editorPanel(c *ui.Context) {
	ui.Column(c).Grow(1).FillHeight().Border(1, c.Theme().Border).Radius(10).Children(func() {
		app.entryHeading(c)
		app.editorToolbar(c)
		app.editorContent(c)
		ui.Row(c).FillWidth().Padding(8, 14).BorderWidth(1, 0, 0, 0).
			BorderColor(c.Theme().Border).Children(func() {
			caption(c, "Markdown · 自动换行").Grow(1)
			caption(c, fmt.Sprintf("%d 字符", len([]rune(app.body))))
		})
	})
}

func (app *application) entryHeading(c *ui.Context) {
	ui.Column(c).FillWidth().Padding(16).Gap(8).Children(func() {
		caption(c, "PROGRESS NOTE")
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Wrap().Children(func() {
			ui.Text(c, app.entryName(app.entry)).FontSize(20).Bold().Grow(1)
			ui.Row(c).Gap(3).Children(func() {
				iconButton(c, "export-entry", "导出 Markdown", downloadIcon).OnClick(app.exportDialog)
				iconButton(c, "rename-entry", "重命名进度记录", editIcon).OnClick(func() {
					app.dialog = dialogState{open: true, kind: "rename-entry", name: app.entryName(app.entry)}
				})
				iconButton(c, "delete-entry", "删除进度记录", trashIcon).OnClick(func() {
					app.dialog = dialogState{open: true, kind: "delete-entry"}
				})
			})
		})
		metadata := app.project.EntryMetadata[app.entry]
		ui.Row(c).Wrap().Gap(12).Children(func() {
			caption(c, "创建："+entryTime(metadata.CreatedAt))
			caption(c, "最后修改："+entryTime(metadata.UpdatedAt))
		})
		ui.Segmented(c.Key("editor-modes"), &app.viewMode, "编辑", "分栏", "预览").Label("编辑视图")
	})
}
