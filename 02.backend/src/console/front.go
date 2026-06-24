package console

import (
	"net/http"
	"path"
	"react_go_app/resources"
	"react_go_app/src/core/environment"
)

var mimeType = map[string]string{
	".html": "text/html",
	".js":   "text/javascript",
	".css":  "text/css",
	".svg":  "image/svg+xml; charset=utf-8",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
}

func ConsoleFront(res http.ResponseWriter, req *http.Request) {

	url := string("/" + req.URL.Path[len(environment.Env.Console.Main):])

	if url == "" || url == "/" {
		url = "/index.html"
	}

	if !resources.ExistConsole(url) {
		http.NotFound(res, req)
		return
	}

	content := resources.GetConsole(url)
	ext := path.Ext(url)
	mime := mimeType[ext]
	if mime != "" {
		res.Header().Set("Content-Type", mime)
	}
	res.Header().Set("Cache-Control", "max-age=3600")
	res.Write(content)
}
