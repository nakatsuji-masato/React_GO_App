package db

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	_ "modernc.org/sqlite"
)

type TableFieldType string

const (
	Int  TableFieldType = "INTEGER"
	Text TableFieldType = "TEXT"
	Bool TableFieldType = "BOOL"
)

type TableField struct {
	Name string
	Type string
}

// Table Class
type Table struct {
	// テーブル名
	Name string
	// マスターモード
	Master bool
	// ID識別子
	IDCode string
	// カラムフィールド
	Fields      []TableField
	_trz        bool
	_trzTx      *sql.Tx
	_trzContext context.Context
}

type SelectInit struct {
	SQL     string
	Where   string
	Limit   int
	OrderBy string
	Bind    []interface{}
	Fields  []string
}

const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// テーブル作成
func (t *Table) Create() {
	fmt.Println("# CreateTable " + t.Name)

	var allFields []string

	if t.Master == true {
		allFields = append(allFields,
			`identify TEXT NOT NULL PRIMARY KEY`,
			`create_dt TEXT NOT NULL DEFAULT (DATETIME('now', 'localtime'))`,
			`update_dt TEXT NOT NULL DEFAULT (DATETIME('now', 'localtime'))`,
		)
	}

	for _, field := range t.Fields {
		allFields = append(allFields, field.Name+" "+field.Type)
	}

	fieldsSQL := strings.Join(allFields, ",\n")

	sql := "create table IF NOT EXISTS " + t.Name + " (\n" + fieldsSQL + "\n)"
	_, err := Que(sql)

	if err != nil {
		panic(err)
	}
}

// レコード取得
func (t *Table) Select(init ...SelectInit) ([]map[string]interface{}, error) {

	var fields string = "*"
	if init[0].Fields != nil && len(init[0].Fields) > 0 {
		fields = strings.Join(init[0].Fields, ",")
	}

	var sql string = "select " + fields + " from " + t.Name
	if init != nil {
		if init[0].SQL != "" {
			sql = init[0].SQL
		}
		if init[0].Where != "" {
			sql += " where " + init[0].Where
		}
		if init[0].OrderBy != "" {
			sql += " order by " + init[0].OrderBy
		}
		if init[0].Limit != 0 {
			sql += " limit " + strconv.Itoa(init[0].Limit)
		}
	}

	//	fmt.Println(sql)
	var bind []interface{}
	if init != nil {
		if init[0].Bind != nil {
			bind = init[0].Bind
		}
	}

	rows, err := Select(sql, bind...)
	if err != nil {
		return nil, err
	}

	return rows, nil
}

// レコード削除
func (t *Table) Delete(identify string) error {
	sql := "delete from " + t.Name + " where identify = ?"
	_, err := Que(sql, []interface{}{identify}...)
	return err
}

// Identify作成
func (t *Table) MakeIdentify() (string, error) {
	b := make([]byte, 20)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	for i := range b {
		b[i] = letters[int(b[i])%len(letters)]
	}
	return string(t.IDCode) + "-" + string(b), nil
}

func (t *Table) GetList() ([]map[string]interface{}, error) {
	viewSQL := "select * from " + t.Name

	res, err := Select(viewSQL)

	if err != nil {
		return nil, err
	}

	return res, nil
}

// レコード詳細取得
func (m *Table) GetOnId(identify string) (map[string]interface{}, error) {

	viewSQL := "select * from " + m.Name + " where identify = ?"

	res, err := Select(viewSQL, []interface{}{
		identify,
	}...)

	if err != nil {
		return nil, err
	}

	return res[0], nil
}
