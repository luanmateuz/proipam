package ui

import (
	"embed"
	"errors"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed all:dist
var embedded embed.FS

const indexFile = "index.html"

var assertPrefixes = []string{"_next/", "_fonts/"}

func dist() (fs.FS, error) {
	return fs.Sub(embedded, "dist")
}

func Available() bool {
	files, err := dist()
	if err != nil {
		return false
	}

	if _, err := fs.Stat(files, indexFile); err != nil {
		return false
	}

	return true
}

type spaHandler struct {
	files     fs.FS
	fileSever http.Handler
	index     []byte
}

func Handler() (http.Handler, error) {
	files, err := dist()
	if err != nil {
		return nil, err
	}

	index, err := fs.ReadFile(files, indexFile)
	if err != nil {
		return nil, errors.New("ui: no interface embedded")
	}

	return &spaHandler{
		files:     files,
		fileSever: http.FileServerFS(files),
		index:     index,
	}, nil
}

func (h *spaHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	name := strings.TrimPrefix(path.Clean("/"+request.URL.Path), "/")
	if name != "" {
		if info, err := fs.Stat(h.files, name); err == nil && !info.IsDir() {
			h.setCacheHeaders(writer, name)
			h.fileSever.ServeHTTP(writer, request)
			return
		}
	}

	h.serveIndex(writer, request)
}

func (h *spaHandler) serveIndex(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	writer.Header().Set("Cache-Control", "no-cache")
	writer.WriteHeader(http.StatusOK)

	if request.Method == http.MethodHead {
		return
	}

	_, _ = writer.Write(h.index)
}

func (h *spaHandler) setCacheHeaders(writer http.ResponseWriter, name string) {
	for _, prefix := range assertPrefixes {
		if strings.HasPrefix(name, prefix) {
			writer.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			return
		}
	}
}
