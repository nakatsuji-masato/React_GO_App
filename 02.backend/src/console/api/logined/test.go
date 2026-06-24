package logined

import (
	"net/http"
	"react_go_app/src/console/api"
)

type ResponseData struct {
	Status bool `json:"status"`
}

/** 認証APIテスト用 */
var Test = api.IAPI{

	// URL
	URL: "/logined",

	// メソッド
	Method: api.GET,

	// 認証機能をtrue
	Authorization: true,

	Event: func(res http.ResponseWriter, req *http.Request) {

		api.Out(res, ResponseData{
			Status: true,
		})
	},
}
