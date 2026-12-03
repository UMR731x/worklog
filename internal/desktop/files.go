package desktop

import (
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

func (app *application) exportDialog() {
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent: app.window, Title: "导出 Markdown", DefaultPath: markdownFilename(app.entryName(app.entry)),
		Filters: []mygo.FileFilter{{Name: "Markdown", Extensions: []string{"md"}}},
	})
	if err != nil {
		app.report(err)
		return
	}
	if path == "" {
		return
	}
	if err := app.exportEntry(path); err != nil {
		app.report(err)
	}
}

// Export the current buffer, including edits whose automatic save has not run yet.
func (app *application) exportEntry(path string) error {
	app.flushEditorEdit()
	return os.WriteFile(path, []byte(app.body), 0644)
}

func markdownFilename(name string) string {
	name = strings.Map(func(char rune) rune {
		if char < 32 || strings.ContainsRune(`<>:"/\|?*`, char) {
			return '_'
		}
		return char
	}, name)
	name = strings.TrimRight(name, ". ")
	if !strings.EqualFold(filepath.Ext(name), ".md") {
		name += ".md"
	}
	return name
}

func (app *application) chooseImages() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: app.window, Title: "插入图片", Multiple: true,
		Filters: []mygo.FileFilter{{Name: "图片", Extensions: []string{"png", "jpg", "jpeg", "gif", "webp", "bmp", "svg", "tif", "tiff"}}},
	})
	if err != nil {
		app.report(err)
		return
	}
	app.insertImages(paths)
}

func (app *application) insertImages(paths []string) bool {
	var links strings.Builder
	for _, path := range paths {
		reference, err := app.importImage(path)
		if err != nil {
			app.report(err)
			break
		}
		if reference != "" {
			fmt.Fprintf(&links, "\n![图片](%s)\n", reference)
		}
	}
	if links.Len() == 0 {
		return false
	}
	app.queueEdit(editorEdit{insert: links.String()})
	return true
}

func (app *application) importImage(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	contentType := mime.TypeByExtension(strings.ToLower(filepath.Ext(path)))
	if contentType == "" {
		header := make([]byte, 512) // DetectContentType examines the first 512 bytes.
		length, err := file.Read(header)
		if err != nil && err != io.EOF {
			return "", err
		}
		contentType = http.DetectContentType(header[:length])
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			return "", err
		}
	}
	if !strings.HasPrefix(contentType, "image/") {
		return "", nil
	}
	return app.work.SaveImage(app.snapshot.Token, app.project.ID, contentType, file)
}

func (app *application) previewOptions(token, projectID string) *markdown.Options {
	return &markdown.Options{LoadImage: func(source string) (ui.ImageSource, error) {
		var content []byte
		var err error
		switch {
		case strings.HasPrefix(source, "sources/"):
			name, decodeErr := url.PathUnescape(strings.TrimPrefix(source, "sources/"))
			if decodeErr != nil {
				return nil, decodeErr
			}
			file, openErr := app.work.Image(token, projectID, name)
			if openErr != nil {
				return nil, openErr
			}
			defer file.Close()
			content, err = io.ReadAll(file)
		case strings.HasPrefix(source, "https://"), strings.HasPrefix(source, "http://"):
			content, err = app.downloadImage(source)
		case strings.HasPrefix(source, "data:image/"):
			metadata, encoded, _ := strings.Cut(source, ",")
			if strings.HasSuffix(metadata, ";base64") {
				content, err = base64.StdEncoding.DecodeString(encoded)
			} else {
				var decoded string
				decoded, err = url.PathUnescape(encoded)
				content = []byte(decoded)
			}
		default:
			return nil, fmt.Errorf("图片路径不受支持：%s", source)
		}
		if err != nil {
			return nil, err
		}
		return ui.DecodeImage(content)
	}}
}

func (app *application) downloadImage(source string) ([]byte, error) {
	request, err := http.NewRequestWithContext(app.ctx, http.MethodGet, source, nil)
	if err != nil {
		return nil, err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("图片下载失败：HTTP %d", response.StatusCode)
	}
	return io.ReadAll(response.Body)
}
