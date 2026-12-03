package main

import (
	"os"
	"path/filepath"

	"worklog/internal/desktop"
	"worklog/internal/platform"
	"worklog/internal/update"
	"worklog/internal/workspace"
)

func main() {
	if err := run(); err != nil {
		platform.ReportError("工作手记启动失败", err.Error())
		os.Exit(1)
	}
}

func run() error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	if err := update.FinishRestart(executable, os.Args[1:]); err != nil {
		platform.ReportError("更新清理提示", err.Error())
	}
	work, err := workspace.Open(filepath.Dir(executable))
	if err != nil {
		return err
	}
	updates := update.New(executable, update.Version)
	defer func() {
		work.Close()
		updates.ReleaseRestart()
	}()
	return desktop.Run(work, updates)
}
