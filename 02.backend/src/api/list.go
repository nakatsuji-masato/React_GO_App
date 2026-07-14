package api

import (
	"react_go_app/libs/api"
	"react_go_app/src/api/login"
	"react_go_app/src/api/logined"
	"react_go_app/src/api/logout"
	"react_go_app/src/api/page2"
)

// APIエンドポイントリスト
var List = []api.IAPI{

	// ログイン/ログアウt
	login.Login,
	logout.Logout,

	// Page2関連API
	page2.List,
	page2.Detail,
	page2.Edit,
	page2.Delete,

	// 認証APIテスト用
	logined.Test,
}
