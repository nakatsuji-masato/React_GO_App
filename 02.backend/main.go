package main

import (
	"fmt"
	"react_go_app/src"
	dbinit "react_go_app/src/db2/init"
)

func main() {

	fmt.Println("---- React + Go App Server ----------------")

	// core.EnableDebugMode()

	// HTTPサーバーを起動
	go src.HttpCreateServer()

	// データベースの接続開始
	dbinit.Init()

	fmt.Println("Please access the URL provided. => http://localhost/#/")
	select {}
}
