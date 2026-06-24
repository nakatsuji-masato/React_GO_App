package console

import (
	"react_go_app/src/console/api"
	"react_go_app/src/console/api/login"
	"react_go_app/src/console/api/logout"
	"react_go_app/src/console/api/page2"
)

// APIエンドポイントリスト
var APIList = []api.IAPI{

	// login/logout
	login.Login,
	logout.Logout,

	// account
	page2.List,
	page2.Detail,
	page2.Edit,
	page2.Delete,
}
