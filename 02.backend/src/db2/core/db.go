package core

import (
	"context"
	"database/sql"
	"strings"
)

var _db *sql.DB
var _tzx *sql.Tx
var _tzctx context.Context

// データベース接続
func Connection() {

	db, err := sql.Open("sqlite", "./.sdb")
	if err != nil {
		panic(err)
	}
	_db = db
}

// データベース切断
func Close() {
	_db.Close()
}

// SQLキュー
func Que(sql string, bind ...any) (sql.Result, error) {
	if _tzx != nil {
		return _tzx.ExecContext(_tzctx, sql, bind...)
	} else {
		return _db.Exec(sql, bind...)
	}
}

// レコード取得
func Select(sql string, bind ...any) ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	//	fmt.Println(sql)
	rows, err := _db.Query(sql, bind...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// ① カラム名を取得
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	// ② カラム数分の受け皿を用意
	values := make([]any, len(columns))
	valuePtrs := make([]any, len(columns))

	for i := range values {
		valuePtrs[i] = &values[i]
	}

	for rows.Next() {
		// scan処理
		err := rows.Scan(valuePtrs...)
		if err != nil {
			panic(err)
		}
		// values に1行分の値が入る
		rowMap := make(map[string]interface{})
		for i, col := range columns {
			rowMap[col] = values[i]
		}
		results = append(results, rowMap)
	}

	return results, nil
}

// レコード登録
func Insert(tableName string, data map[string]interface{}) error {

	var keys []string
	var binds []string
	var values []interface{}

	for key, val := range data {
		keys = append(keys, key)
		binds = append(binds, "?")
		values = append(values, val)
	}

	sql := `insert into ` + tableName + ` (` + strings.Join(keys, ",") + `) values (` + strings.Join(binds, ",") + `)`

	_, err := Que(sql, values...)
	return err
}

// レコード更新
func Update(tableName string, identify string, data map[string]interface{}) error {

	var setSqls []string
	var values []interface{}

	for key, val := range data {
		setSqls = append(setSqls, key+" = ?")
		values = append(values, val)
	}

	sql := "update " + tableName + " set " + strings.Join(setSqls, ",") + ", update_dt = DATETIME('now', 'localtime') where identify = ?"
	values = append(values, identify)

	_, err := Que(sql, values...)

	return err
}

// トランザクション処理
func Transaction(callback func() error) error {
	var err error
	_tzctx = context.Background()
	_tzx, err = _db.BeginTx(_tzctx, nil)
	if err != nil {
		return err
	}
	defer _tzx.Rollback()

	err = callback()
	if err != nil {
		_tzx.Rollback()
		return err
	}

	err = _tzx.Commit()
	if err != nil {
		return err
	}

	_tzx = nil
	_tzctx = nil

	return nil
}

// トランザクション時ロールバック
func Rollback() error {
	if _tzx != nil {
		return _tzx.Rollback()
	}
	return nil
}
