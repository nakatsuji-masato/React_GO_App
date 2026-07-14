package libs

import "fmt"

var debugMode = false

func Debug(message any) {
	if debugMode == true {
		fmt.Println(message)
	}
}

func EnableDebugMode() {
	debugMode = true
}
