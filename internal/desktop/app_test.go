package desktop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"worklog/assets"
	"worklog/internal/update"
	"worklog/internal/workspace"
)

func nativeTestApp(t *testing.T) (*application, *ui.Tester, string) {
	t.Helper()
	base := t.TempDir()
	work, err := workspace.Open(base)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { work.Close() })
	app, err := newApplication(work, update.New(filepath.Join(base, "worklog"), "v0.5.0-dev"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.cancel)
	return app, ui.NewTester(app.view, 1280, 820), base
}

func click(t *testing.T, view *ui.Tester, label string) {
	t.Helper()
	if err := view.Click(label); err != nil {
		t.Fatalf("click %q: %v", label, err)
	}
}

func createNativeProject(t *testing.T, view *ui.Tester, name string) {
	t.Helper()
	click(t, view, "新建项目")
	click(t, view, "项目名称")
	view.Type(name)
	click(t, view, "创建项目")
	click(t, view, "添加第一条进度")
}

func TestNativeEditingAndEntryActions(t *testing.T) {
	app, view, base := nativeTestApp(t)
	createNativeProject(t, view, "原生界面测试")
	id, firstKey := app.project.ID, app.entry
	click(t, view, "Markdown 正文")
	view.Type("## 今日进展\n完成原生窗口迁移。")
	view.Advance(autosaveDelay)
	project, err := app.work.Project(app.snapshot.Token, id)
	if err != nil || project.Entries[firstKey] != app.body || app.savedBody != app.body {
		t.Fatalf("autosave: project=%+v body=%q err=%v", project, app.body, err)
	}
	click(t, view, "新增进度")
	secondKey := app.entry
	if firstKey == secondKey || len(app.entries) != 2 {
		t.Fatal("adding a same-day entry overwrote its predecessor")
	}
	click(t, view, "Markdown 正文")
	view.Type("第二条，切换时保存。")
	click(t, view, "进度记录："+firstKey)
	if app.project.Entries[secondKey] != "第二条，切换时保存。" {
		t.Fatal("navigation did not save the previous entry")
	}
	createdAt := app.project.EntryMetadata[firstKey].CreatedAt
	click(t, view, "重命名进度记录")
	click(t, view, "记录名称")
	view.Key(ui.Cmd, ui.KeyA)
	view.Type("迁移完成 / 验收.MD")
	click(t, view, "保存名称")
	if app.entry != firstKey || app.entryName(firstKey) != "迁移完成 / 验收.MD" ||
		!app.project.EntryMetadata[firstKey].CreatedAt.Equal(createdAt) {
		t.Fatal("rename changed entry identity or creation time")
	}
	click(t, view, "项目状态")
	if err := view.ChooseMenuItem("Done"); err != nil {
		t.Fatal(err)
	}
	if app.project.Status != "Done" {
		t.Fatal("status menu did not persist the selection")
	}
	click(t, view, "删除进度记录")
	view.Key(0, ui.KeyEnter) // Destructive action must not be the default.
	if len(app.entries) != 2 {
		t.Fatal("Enter deleted an entry without choosing the destructive action")
	}
	click(t, view, "删除进度记录")
	click(t, view, "确认删除")
	if len(app.entries) != 1 || app.entry != secondKey {
		t.Fatal("delete did not select the remaining entry")
	}
	reopened, err := workspace.Open(base)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	snapshot, err := reopened.Snapshot()
	if err != nil || len(snapshot.Projects) != 1 || snapshot.Projects[0].Status != "Done" {
		t.Fatalf("restart persistence: %+v, %v", snapshot, err)
	}
}

func TestNativeFailedSavePreservesEditorAndExport(t *testing.T) {
	app, view, _ := nativeTestApp(t)
	createNativeProject(t, view, "保存失败测试")
	entry := app.entry
	app.work.Close() // Simulate an unavailable data directory at the I/O boundary.
	click(t, view, "Markdown 正文")
	view.Type("尚未保存的中文正文\n![图片](sources/original.png)")
	view.Advance(autosaveDelay)
	if !app.saveFailed || app.body == "" {
		t.Fatal("failed autosave discarded the buffer or hid the failure")
	}
	click(t, view, "新增进度")
	if app.entry != entry || len(app.entries) != 1 {
		t.Fatal("navigation proceeded after a failed save")
	}
	path := filepath.Join(t.TempDir(), markdownFilename("方案/中文.MD"))
	if err := app.exportEntry(path); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil || string(content) != app.body || filepath.Ext(path) != ".MD" {
		t.Fatalf("export lost unsaved Markdown: %q, %v", content, err)
	}
}

func TestNativeImagePasteFormattingAndPreview(t *testing.T) {
	app, view, _ := nativeTestApp(t)
	createNativeProject(t, view, "图片测试")
	click(t, view, "Markdown 正文")
	view.Type("中文")
	view.Key(ui.Cmd, ui.KeyA)
	click(t, view, "粗体")
	if app.body != "**中文**" {
		t.Fatalf("toolbar lost the Unicode selection: %q", app.body)
	}
	view.Key(ui.Cmd, ui.KeyZ)
	if app.body != "中文" {
		t.Fatalf("formatting was not one undo step: %q", app.body)
	}
	view.Key(ui.Cmd, ui.KeyEnd)
	view.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, assets.Icon))))
	view.Key(ui.Cmd, ui.KeyV)
	_, reference, found := strings.Cut(app.body, "![图片](")
	if !found {
		t.Fatalf("image paste did not insert Markdown: %q", app.body)
	}
	reference, _, _ = strings.Cut(reference, ")")
	if source, err := app.preview.LoadImage(reference); err != nil || source == nil {
		t.Fatalf("project image preview: %v", err)
	}
	if _, err := app.preview.LoadImage("sources/../../settings.json"); err == nil {
		t.Fatal("preview read outside the project's sources directory")
	}
	view.Key(ui.Cmd, ui.KeyZ)
	if app.body != "中文" {
		t.Fatalf("image paste was not one undo step: %q", app.body)
	}
	path := filepath.Join(t.TempDir(), "图片.png")
	if err := os.WriteFile(path, assets.Icon, 0600); err != nil {
		t.Fatal(err)
	}
	rect, _ := view.Find("Markdown 正文")
	if !view.DropFiles(rect.X+20, rect.Y+20, path) || !strings.Contains(app.body, "sources/") {
		t.Fatal("dropping an image did not insert its local reference")
	}
	click(t, view, "分栏")
	if _, ok := view.Find("Markdown 正文"); !ok {
		t.Fatal("split mode lost the editor")
	}
	click(t, view, "预览")
	click(t, view, "编辑")
	click(t, view, "Markdown 正文")
	view.Key(ui.Cmd, ui.KeyS)
	if app.body != app.savedBody {
		t.Fatal("manual save lost edits after changing view modes")
	}
}

func TestNativeDirectorySwitchPreservesSettings(t *testing.T) {
	app, view, base := nativeTestApp(t)
	if err := app.work.SetTheme("dark"); err != nil {
		t.Fatal(err)
	}
	app.theme = "dark"
	createNativeProject(t, view, "保留在原目录")
	click(t, view, "Markdown 正文")
	view.Type("切换目录前保存")
	originalID, originalEntry := app.project.ID, app.entry
	other, _, _ := nativeTestApp(t)
	if err := other.createProject("已有项目", "Pending"); err != nil {
		t.Fatal(err)
	}
	click(t, view, "设置")
	click(t, view, "工作目录路径")
	view.Key(ui.Cmd, ui.KeyA)
	view.Type(other.snapshot.Directory)
	click(t, view, "应用目录")
	if app.snapshot.Directory != other.snapshot.Directory || len(app.snapshot.Projects) != 1 ||
		app.snapshot.Projects[0].Name != "已有项目" {
		t.Fatal("directory switch did not load existing projects")
	}
	content, err := os.ReadFile(filepath.Join(base, "data", originalID, "project.json"))
	if err != nil || !strings.Contains(string(content), "切换目录前保存") || !strings.Contains(string(content), originalEntry) {
		t.Fatalf("original directory's edits were lost: %s, %v", content, err)
	}
	reopened, err := workspace.Open(base)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	snapshot, err := reopened.Snapshot()
	if err != nil || reopened.Theme() != "dark" || snapshot.Directory != other.snapshot.Directory {
		t.Fatalf("settings did not survive restart: %+v, %v", snapshot, err)
	}
}
