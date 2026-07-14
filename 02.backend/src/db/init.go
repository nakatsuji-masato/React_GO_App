/**
 * DB初期設定
 */
package db

import (
	"react_go_app/libs/db"
	"react_go_app/src/db/env"
	"react_go_app/src/db/m_account"
	"react_go_app/src/db/t_account_authoricate"
)

func Init() {

	// DB接続
	db.Connection()

	// テーブル作成
	env.Create()
	m_account.Create()
	t_account_authoricate.Create()

	/*
		m_account.Insert(m_account.TableData{
			User:     "admin",
			Password: "12345",
			Email:    "test@email.com",
		})
	*/
}
