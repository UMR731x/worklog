package desktop

import (
	"bytes"
	"errors"
	"strings"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

type editorEdit struct {
	prefix, suffix, placeholder string
	block                       bool
	insert                      string
}

func (app *application) editorToolbar(c *ui.Context) {
	ui.Row(c).FillWidth().Wrap().Gap(4).Padding(6, 10).
		BorderWidth(1, 0, 1, 0).BorderColor(c.Theme().Border).Children(func() {
		formats := []struct {
			label string
			edit  editorEdit
		}{
			{"H2", editorEdit{prefix: "## ", placeholder: "标题", block: true}},
			{"粗体", editorEdit{prefix: "**", suffix: "**", placeholder: "粗体文字"}},
			{"斜体", editorEdit{prefix: "*", suffix: "*", placeholder: "斜体文字"}},
			{"列表", editorEdit{prefix: "- ", placeholder: "工作事项", block: true}},
			{"待办", editorEdit{prefix: "- [ ] ", placeholder: "待办事项", block: true}},
			{"代码", editorEdit{prefix: "```\n", suffix: "\n```", placeholder: "代码", block: true}},
			{"链接", editorEdit{prefix: "[", suffix: "](https://)", placeholder: "链接文字"}},
		}
		for _, format := range formats {
			ui.Button(c.Key(format.label), format.label).FontSize(11).Padding(5, 7).
				OnClick(func() { app.queueEdit(format.edit) })
		}
		ui.Button(c, "图片").FontSize(11).Padding(5, 7).OnClick(app.chooseImages)
		ui.Box(c).Grow(1)
		ui.Button(c, "保存").FontSize(11).Padding(5, 7).OnClick(func() {
			if err := app.save(); err != nil {
				app.report(err)
			}
		})
	})
}

func (app *application) editorContent(c *ui.Context) {
	ui.Box(c).FillWidth().Grow(1).Children(func() {
		switch app.viewMode {
		case 0:
			app.textEditor(c)
		case 1:
			ui.SplitPercent(c, &app.editorPercent,
				func() { app.textEditor(c) }, func() { app.markdownPreview(c) },
			).Fill()
		case 2:
			app.markdownPreview(c)
		}
	})
}

func (app *application) textEditor(c *ui.Context) {
	services := c.Services()
	input := ui.TextArea(c.Key(app.project.ID+"/"+app.entry), &app.body).
		Bind(&app.editor).Label("Markdown 正文").Placeholder("记录今天的工作进展…").
		Fill().Padding(16).FontSize(14).ReadOnly(app.installing).
		OnPaste(func(string) bool { return app.pasteImages(services) })
	if paths := input.DroppedFiles(); len(paths) > 0 {
		app.insertImages(paths)
	}
	if edit := app.pendingEdit; edit != nil {
		start, end := input.TextSelection()
		replacement, selectedStart, selectedEnd := edit.replacement(app.body, start, end)
		input.ReplaceText(start, end, replacement).SetTextSelection(selectedStart, selectedEnd)
		app.pendingEdit = nil
	}
	app.selectionStart, app.selectionEnd = input.TextSelection()
	if input.Changed() {
		app.edited(c.Now())
	}
}

func (app *application) markdownPreview(c *ui.Context) {
	ui.Scroll(c.Key("markdown-preview/" + app.project.ID + "/" + app.entry)).Fill().Padding(20).Children(func() {
		if strings.TrimSpace(app.body) == "" {
			caption(c, "在编辑区写下内容，这里会显示 Markdown 预览。")
		} else {
			markdown.View(c, app.body, app.preview)
		}
	})
}

func (app *application) queueEdit(edit editorEdit) {
	app.pendingEdit = &edit
	if app.viewMode == 2 {
		app.viewMode = 0
	}
	app.editor.Focus()
}

func (edit editorEdit) replacement(body string, start, end int) (string, int, int) {
	if edit.insert != "" {
		caret := start + len([]rune(edit.insert))
		return edit.insert, caret, caret
	}
	runes := []rune(body)
	selected := string(runes[start:end])
	if selected == "" {
		selected = edit.placeholder
	}
	prefix := edit.prefix
	if edit.block && start > 0 && runes[start-1] != '\n' {
		prefix = "\n" + prefix
	}
	selectedStart := start + len([]rune(prefix))
	return prefix + selected + edit.suffix, selectedStart, selectedStart + len([]rune(selected))
}

// A save or navigation can run before the next frame applies a toolbar insertion.
func (app *application) flushEditorEdit() {
	if app.pendingEdit == nil {
		return
	}
	start, end := app.selectionStart, app.selectionEnd
	replacement, selectedStart, selectedEnd := app.pendingEdit.replacement(app.body, start, end)
	runes := []rune(app.body)
	app.body = string(runes[:start]) + replacement + string(runes[end:])
	app.selectionStart, app.selectionEnd = selectedStart, selectedEnd
	app.pendingEdit = nil
}

func (app *application) pasteImages(services ui.Services) bool {
	clipboard := services.ReadClipboardData(transfer.PNG, transfer.FileList)
	content, err := clipboard.Read(transfer.PNG)
	if err == nil {
		path, err := app.work.SaveImage(app.snapshot.Token, app.project.ID, "image/png", bytes.NewReader(content))
		if err != nil {
			app.report(err)
		} else {
			app.queueEdit(editorEdit{insert: "\n![图片](" + path + ")\n"})
		}
		return true
	}
	if !errors.Is(err, transfer.ErrFormat) {
		app.report(err)
		return true
	}
	paths, err := clipboard.Files()
	if err != nil && !errors.Is(err, transfer.ErrFormat) {
		app.report(err)
	}
	return app.insertImages(paths)
}
