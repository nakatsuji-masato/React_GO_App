/**
 * DB初期設定
 */
package init

import (
	"react_go_app/src/db2/core"
	"react_go_app/src/db2/tables/env"
	"react_go_app/src/db2/tables/m_account"
)

func Init() {

	// DB接続
	core.Connection()

	// テーブル作成
	env.Create()
	m_account.Create()
}
