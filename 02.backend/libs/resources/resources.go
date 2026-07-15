// リソースファイル管理用
package resources

import (
	"embed"
	"io"
)

//go:embed console/*
var _console embed.FS

func ExistConsole(path string) bool {
	_, err := _console.Open("console" + path)
	if err != nil {
		return false
	}
	return true
}

// Console用リソースファイルの取得
func GetConsole(path string) []byte {

	file, err := _console.Open("console" + path)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	read, err := io.ReadAll(file)
	if err != nil {
		panic(err)
	}

	return read
}
