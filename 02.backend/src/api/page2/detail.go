package page2

import (
	"net/http"
	"react_go_app/libs/api"
	"react_go_app/libs/method"
)

type ResponseDetail struct {
	Status bool      `json:"status"`
	Data   Page2Data `json:"data"`
}

// Domain詳細情報取得
var Detail = api.IAPI{

	// URL
	URL: "/page2/detail",

	Method: method.GET,

	Event: func(res http.ResponseWriter, req *http.Request) {

		query := req.URL.Query()

		id := query.Get("id")
		if id == "" {
			api.InternalServerError(res)
			return
		}

		data := GetStub(id)
		if data.Id == "" {
			api.InternalServerError(res)
			return
		}

		api.Out(res, ResponseDetail{
			Status: true,
			Data:   data,
		})
	},
}
