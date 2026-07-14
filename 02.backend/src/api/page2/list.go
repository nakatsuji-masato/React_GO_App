package page2

import (
	"net/http"
	"react_go_app/libs/api"
	"react_go_app/libs/method"
)

type ResponseList struct {
	Status bool        `json:"status"`
	List   []Page2Data `json:"list"`
}

// Domain一覧取得
var List = api.IAPI{

	// URL
	URL: "/page2/list",

	Method: method.GET,

	Event: func(res http.ResponseWriter, req *http.Request) {

		api.Out(res, ResponseList{
			Status: true,
			List:   Stub(),
		})
	},
}
