/**
 * DB初期設定
 */
package init

import (
	"react_go_app/src/db2/core"
	"react_go_app/src/db2/tables/env"
	"react_go_app/src/db2/tables/m_account"
	"react_go_app/src/db2/tables/t_account_authoricate"
)

func Init() {

	// DB接続
	core.Connection()

	// テーブル作成
	env.Create()
	m_account.Create()
	t_account_authoricate.Create()

	// 初期段階の場合は初期管理アカウントをInsert
	/*
		m_account.Insert(m_account.TableData{
			User:     "admin",
			Password: "12345",
			Email:    "test@gmail.com",
		})
	*/
}
