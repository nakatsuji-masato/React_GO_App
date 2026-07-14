package main

import (
	"fmt"
	"react_go_app/libs"
	"react_go_app/src/db"
	//dbinit "react_go_app/src/db2/init"
)

func main() {

	fmt.Println("---- React + Go App Server ----------------")

	// core.EnableDebugMode()

	// HTTPサーバーを起動
	go libs.HttpCreateServer()

	// データベースの接続開始
	db.Init()

	fmt.Println("Please access the URL provided. => http://localhost/#/")
	select {}
}
