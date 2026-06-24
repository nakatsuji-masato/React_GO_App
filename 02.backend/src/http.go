package src

import (
	"net/http"
)

func HttpCreateServer() {
	http.HandleFunc("/", DefaultListen)
	err := http.ListenAndServe(":80", nil)
	if err != nil {
		panic(err)
	}
}
