package logined

import (
	"net/http"
	"react_go_app/libs/api"
	"react_go_app/libs/method"
)

type ResponseData struct {
	Status bool `json:"status"`
}

/** 認証APIテスト用 */
var Test = api.IAPI{

	// URL
	URL: "/logined",

	// メソッド
	Method: method.GET,

	// 認証機能をtrue
	Authorization: true,

	Event: func(res http.ResponseWriter, req *http.Request) {

		api.Out(res, ResponseData{
			Status: true,
		})
	},
}
