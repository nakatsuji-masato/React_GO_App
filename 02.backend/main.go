package main

import (
	"fmt"
	"react_go_app/src"
	dbinit "react_go_app/src/db2/init"
)

func main() {

	fmt.Println("React+Go App Server")

	// HTTPサーバーを起動
	go src.HttpCreateServer()

	// データベースの接続開始
	dbinit.Init()

	fmt.Println("http://localhost/#/")
	select {}
}
