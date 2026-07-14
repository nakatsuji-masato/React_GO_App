package logout

import (
	"net/http"
	"react_go_app/libs/api"
	"react_go_app/libs/method"
)

type ResponseLogout struct {
	Status bool `json:"status"`
}

var Logout = api.IAPI{

	URL: "/logout",

	Method: method.GET,

	Event: func(res http.ResponseWriter, req *http.Request) {

		api.Out(res, ResponseLogout{
			Status: true,
		})
	},
}
