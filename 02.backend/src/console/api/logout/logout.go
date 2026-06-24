package logout

import (
	"net/http"
	"react_go_app/src/console/api"
)

type ResponseLogout struct {
	Status bool `json:"status"`
}

var Logout = api.IAPI{

	URL: "/logout",

	Method: api.GET,

	Event: func(res http.ResponseWriter, req *http.Request) {

		api.Out(res, ResponseLogout{
			Status: true,
		})
	},
}
