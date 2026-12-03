package desktop

import "github.com/egoist/mygo/ui"

// These paths are shared with the original Worklog interface.
var (
	plusIcon     = pathIcon("M12 5v14M5 12h14")
	folderIcon   = pathIcon("M3 7V5h6l2 3h10v12H3ZM3 8h8")
	editIcon     = pathIcon("m15 5 4 4M4 20l4-1L20 7a2.8 2.8 0 0 0-4-4L4 15ZM4 20h16")
	trashIcon    = pathIcon("M3 6h18M9 6V3h6v3M5 6l1 15h12l1-15M10 10v7M14 10v7")
	downloadIcon = pathIcon("M12 3v12m-5-5 5 5 5-5M4 16v5h16v-5")
	powerIcon    = pathIcon("M12 2v10M6.3 5.5a9 9 0 1 0 11.4 0")
	closeIcon    = pathIcon("m6 6 12 12M18 6 6 18")
)

func pathIcon(path string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="` + path + `"/></svg>`))
}

func iconButton(c *ui.Context, key, label string, icon *ui.SVG) ui.Element {
	return ui.Button(c.Key(key), "").Size(30, 30).Padding(6).Label(label).Tooltip(label).
		Children(func() { ui.Icon(c, icon).Size(16, 16) })
}
