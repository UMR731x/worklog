package desktop

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (app *application) checkUpdates(force bool) {
	app.checking = true
	go func() {
		status := app.updates.Check(app.ctx, force)
		app.window.Update(func() {
			app.updateStatus = status
			app.checking = false
		})
	}()
}

func (app *application) installUpdate() {
	if err := app.save(); err != nil {
		app.report(err)
		return
	}
	app.installing = true
	go func() {
		err := app.updates.Install(app.ctx)
		app.window.Update(func() {
			if err != nil {
				app.installing = false
				app.updateStatus.Error = err.Error()
				return
			}
			app.installed = true
			mygo.App.Quit()
		})
	}()
}

func (app *application) updateDialog(c *ui.Context) {
	ui.DialogBase(c.Key("update-dialog"), &app.updateOpen, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, 0.4))
		panel.Width(480).Padding(24).Gap(16).Radius(12).Background(c.Theme().Background).Children(func() {
			ui.Text(c, "软件更新").FontSize(20).Bold()
			ui.Text(c, "当前版本："+app.updateStatus.Current).FontSize(13)
			message := "每天启动时自动检查 GitHub Release。"
			if app.installing {
				message = "正在下载并安装新版，完成后将自动重启…"
			} else if app.checking {
				message = "正在连接 GitHub…"
			} else if app.updateStatus.Available {
				message = "发现新版本：" + app.updateStatus.Latest
			} else if app.updateStatus.Latest != "" {
				message = "当前已是最新版本。"
			}
			ui.Text(c, message).FillWidth()
			if app.updateStatus.Error != "" {
				ui.Text(c, app.updateStatus.Error).FillWidth().FontSize(12).TextColor(c.Theme().Danger)
			}
			if app.updateStatus.URL != "" {
				services := c.Services()
				ui.Button(c, "查看发布说明").OnClick(func() { services.OpenURL(app.updateStatus.URL) })
			}
			ui.Row(c).FillWidth().Justify(ui.End).Wrap().Gap(10).Children(func() {
				ui.Button(c, "关闭").OnClick(func() { app.updateOpen = false })
				ui.Button(c, "检查更新").Disabled(app.checking || app.installing).
					OnClick(func() { app.checkUpdates(true) })
				if app.updateStatus.Available {
					ui.PrimaryButton(c, "下载并更新").Disabled(app.checking || app.installing).
						OnClick(app.installUpdate)
				}
			})
		})
	})
}
