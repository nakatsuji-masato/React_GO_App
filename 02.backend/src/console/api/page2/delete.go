package page2

import (
	"net/http"
	"react_go_app/src/console/api"
)

// リクエストデータ
type RequestDelete struct {
	Identify string `json:"id"`
}

// レスポンスデータ
type ResponseDelete struct {
	Status bool `json:"status"`
}

// Storage削除
var Delete = api.IAPI{

	// URL
	URL: "/page2/delete",

	Method: api.DELETE,

	// 認証ON
	Authorization: true,

	Event: func(res http.ResponseWriter, req *http.Request) {

		// 削除対象のID取得
		var body RequestDelete
		err := api.GetBody(req, &body)
		if err != nil {
			api.InternalServerError(res)
			return
		}

		if body.Identify == "" {
			api.InternalServerError(res)
			return
		}

		/*
		*
		*
		*
		 */
		if err != nil {
			api.InternalServerError(res)
			return
		}

		api.Out(res, ResponseDelete{
			Status: true,
		})
	},
}
