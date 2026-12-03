package desktop

import (
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"worklog/internal/workspace"
)

const autosaveDelay = 600 * time.Millisecond

var statuses = []string{"Doing", "Done", "Pending"}

func (app *application) saveThen(action func() error) bool {
	if err := app.save(); err != nil {
		app.report(err)
		return false
	}
	if err := action(); err != nil {
		app.report(err)
		return false
	}
	return true
}

func (app *application) save() error {
	app.flushEditorEdit()
	app.saveAt = time.Time{}
	if app.project == nil || app.entry == "" {
		return nil
	}
	if app.body != app.savedBody {
		project, err := app.work.SaveEntry(app.snapshot.Token, app.project.ID, app.entry, app.body)
		if err != nil {
			app.saveFailed = true
			app.saveMessage = "保存失败 · 内容仍在编辑区"
			return err
		}
		app.project = &project
		app.savedBody = app.body
		app.updateSummary(project.Summary())
	}
	app.saveFailed = false
	app.saveMessage = "所有更改已保存"
	return nil
}

func (app *application) edited(now time.Time) {
	app.saveFailed = false
	app.saveMessage = "有未保存的更改"
	app.saveAt = now.Add(autosaveDelay)
}

func (app *application) autosave(c *ui.Context) {
	if app.saveAt.IsZero() {
		return
	}
	remaining := app.saveAt.Sub(c.Now())
	if remaining > 0 {
		c.After(remaining)
		return
	}
	if err := app.save(); err != nil {
		app.report(err)
	}
	c.Invalidate()
}

func (app *application) updateSummary(summary workspace.Summary) {
	for index := range app.snapshot.Projects {
		if app.snapshot.Projects[index].ID == summary.ID {
			app.snapshot.Projects[index] = summary
			return
		}
	}
	app.snapshot.Projects = append([]workspace.Summary{summary}, app.snapshot.Projects...)
}

func (app *application) selectProject(id string) {
	app.saveThen(func() error {
		project, err := app.work.Project(app.snapshot.Token, id)
		if err == nil {
			app.activateProject(project, "")
		}
		return err
	})
}

func (app *application) activateProject(project workspace.Project, entry string) {
	app.project = &project
	app.entries = make([]string, 0, len(project.Entries))
	for key := range project.Entries {
		app.entries = append(app.entries, key)
	}
	sort.Slice(app.entries, func(i, j int) bool {
		return app.order.CompareString(app.entries[i], app.entries[j]) > 0
	})
	if entry == "" && len(app.entries) > 0 {
		entry = app.entries[0]
	}
	app.entry = entry
	app.updateSummary(project.Summary())
	app.loadEntry()
}

func (app *application) selectEntry(key string) {
	app.saveThen(func() error {
		app.entry = key
		app.loadEntry()
		return nil
	})
}

func (app *application) loadEntry() {
	app.body = app.project.Entries[app.entry]
	app.savedBody = app.body
	app.pendingEdit = nil
	app.selectionStart, app.selectionEnd = 0, 0
	app.saveAt = time.Time{}
	app.saveFailed = false
	app.saveMessage = "所有更改已保存"
	app.preview = app.previewOptions(app.snapshot.Token, app.project.ID)
}

func (app *application) createProject(name, status string) error {
	project, err := app.work.Create(app.snapshot.Token, name, status)
	if err == nil {
		app.activateProject(project, "")
	}
	return err
}

func (app *application) addEntry() {
	app.saveThen(func() error {
		project, key, err := app.work.AddEntry(app.snapshot.Token, app.project.ID, time.Now().Format(time.DateOnly))
		if err == nil {
			app.activateProject(project, key)
			app.viewMode = 0
			app.editor.Focus()
		}
		return err
	})
}

func (app *application) changeStatus(status string) {
	app.saveThen(func() error {
		project, err := app.work.SetStatus(app.snapshot.Token, app.project.ID, status)
		if err == nil {
			app.project = &project
			app.updateSummary(project.Summary())
		}
		return err
	})
}

func (app *application) renameEntry(name string) error {
	project, err := app.work.RenameEntry(app.snapshot.Token, app.project.ID, app.entry, name)
	if err == nil {
		app.activateProject(project, app.entry)
	}
	return err
}

func (app *application) deleteEntry() error {
	project, err := app.work.DeleteEntry(app.snapshot.Token, app.project.ID, app.entry)
	if err == nil {
		app.activateProject(project, "")
	}
	return err
}

func (app *application) deleteProject() error {
	if err := app.work.Delete(app.snapshot.Token, app.project.ID); err != nil {
		return err
	}
	snapshot, err := app.work.Snapshot()
	if err == nil {
		app.applySnapshot(snapshot)
	}
	return err
}

func (app *application) switchDirectory(directory string) error {
	snapshot, err := app.work.Switch(app.snapshot.Token, directory)
	if err == nil {
		app.applySnapshot(snapshot)
	}
	return err
}

func (app *application) applySnapshot(snapshot workspace.Snapshot) {
	app.snapshot = snapshot
	app.project = nil
	app.entries = nil
	app.entry, app.body, app.savedBody, app.search = "", "", "", ""
	app.pendingEdit = nil
	app.preview = nil
	app.saveAt = time.Time{}
	app.saveFailed = false
	app.saveMessage = "准备就绪"
}

func (app *application) visibleProjects() []workspace.Summary {
	query := strings.ToLower(strings.TrimSpace(app.search))
	var visible []workspace.Summary
	for _, project := range app.snapshot.Projects {
		for index, status := range statuses {
			if project.Status == status && app.filters[index] && strings.Contains(strings.ToLower(project.Name), query) {
				visible = append(visible, project)
			}
		}
	}
	return visible
}

func (app *application) entryName(key string) string {
	if name := app.project.EntryMetadata[key].Name; name != "" {
		return name
	}
	return key
}

func entryTime(value time.Time) string {
	if value.IsZero() {
		return "未记录"
	}
	return value.Local().Format("2006-01-02 15:04")
}
