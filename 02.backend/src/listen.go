package src

import (
	"net/http"
	"react_go_app/src/console"
	"react_go_app/src/core/environment"
	"strings"
)

func DefaultListen(res http.ResponseWriter, req *http.Request) {

	var url string = req.URL.Path + "/"

	if strings.Index(url, environment.Env.Console.Main) == 0 {
		if strings.Index(url, environment.Env.Console.API+"/") == 0 {
			console.ConsoleAPI(res, req)
		} else {
			console.ConsoleFront(res, req)
		}
	} else {
		res.Write([]byte("No Side"))
	}
}
