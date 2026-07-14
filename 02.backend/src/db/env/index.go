/**
 * Table
 * env
 */
package env

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"react_go_app/libs/db"
	"react_go_app/libs/environment"
)

var tableName = "env"

// テーブル作成
func Create() {

	createSQL := `create table if not exists ` + tableName + ` (
		name TEXT NOT NULL,
		value TEXT NOT NULL,
		PRIMARY KEY (name)
	)`

	_, err := db.Que(createSQL)

	if err != nil {
		fmt.Println(err)
	}

	Init()
}

// 設定
func Set(name string, value string) {

	deleteSQL := `delete from ` + tableName + ` where name = ?`

	_, err := db.Que(deleteSQL, []interface{}{
		name,
	}...)

	if err != nil {
		fmt.Println(err)
	}

	err = db.Insert(tableName, map[string]interface{}{
		"name":  name,
		"value": value,
	})

	if err != nil {
		fmt.Println(err)
	}
}

// 取得
func Get(name string) (string, error) {

	selectSQL := `select value from ` + tableName + ` where name = ?`

	res, err := db.Select(selectSQL, []interface{}{
		name,
	}...)

	if err != nil {
		return "", err
	}

	if len(res) != 0 {
		return res[0]["value"].(string), nil
	}

	return "", nil
}

func makeAphs() string {
	lbm := "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz;=-_@+|^~,.;:[]()%$#"
	aphs := ""
	for m := 0; m < 64; m++ {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(lbm))))
		word := lbm[n.Int64()]
		aphs += string(word)
	}
	return aphs
}

func initName() {
	Name, err := Get("name")
	if err != nil {
		fmt.Println(err)
		return
	}

	if Name != "" {
		environment.Env.Name = Name
	} else {
		Name = "System Name"
		Set("name", Name)
	}
}

func initAPHS() {
	APHS, err := Get("aphs")
	if err != nil {
		fmt.Println(err)
		return
	}

	if APHS != "" {
		environment.Env.APHS = APHS
	} else {
		fmt.Println("make APHS")
		APHS = makeAphs()
		Set("aphs", APHS)
	}
}

// 初期設定
func Init() {
	initName()
	initAPHS()
}
