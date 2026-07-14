package libs

import (
	"net/http"
	"react_go_app/libs/environment"
	"strings"
)

func HttpCreateServer() {
	http.HandleFunc("/", DefaultListen)
	err := http.ListenAndServe(":80", nil)
	if err != nil {
		panic(err)
	}
}

func DefaultListen(res http.ResponseWriter, req *http.Request) {

	var url string = req.URL.Path + "/"

	if strings.Index(url, environment.Env.Console.Main) == 0 {
		if strings.Index(url, environment.Env.Console.API) == 0 {
			ConsoleAPI(res, req)
		} else {
			ConsoleFront(res, req)
		}
	} else {
		res.Write([]byte("No Side"))
	}
}
