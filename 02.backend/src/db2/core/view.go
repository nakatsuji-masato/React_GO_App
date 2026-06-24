package core

import (
	"fmt"
	"strings"
)

// View構造体
type View struct {
	View string
	SQL  string
}

// ビュー作成
func (v *View) Create() {
	fmt.Println("Create View " + v.View)
	sql := "create view IF NOT EXISTS " + v.View + " as " + v.SQL
	Que(sql)
}

// レコード一覧取得
func (v *View) GetList(fields []string) ([]map[string]interface{}, error) {
	return Select(`select ` + strings.Join(fields, ",") + ` from ` + v.View)
}

// レコード詳細取得
func (v *View) Get(identify string, fields []string) (map[string]interface{}, error) {
	res, err := Select(`select `+strings.Join(fields, ",")+` from `+v.View+` where identify = ?`, []interface{}{identify}...)
	if len(res) == 0 {
		return nil, err
	}
	return res[0], err
}
