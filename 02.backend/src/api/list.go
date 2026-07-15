package api

import (
	"react_go_app/libs/api"
	"react_go_app/src/api/logined"
	"react_go_app/src/api/page2"
	"react_go_app/src/api/users"
)

// APIエンドポイントリスト
var List = []api.IAPI{

	// Page2関連API
	page2.List,
	page2.Detail,
	page2.Edit,
	page2.Delete,

	// 認証APIテスト用
	logined.Test,

	// ユーザーログイン/ログアウト/登録
	users.Login,
	users.UserCreate,
	users.Logout,
}
