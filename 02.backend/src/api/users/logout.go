package users

import (
	"net/http"
	"react_go_app/libs/api"
	"react_go_app/libs/method"
	"react_go_app/src/db/t_account_authoricate"
)

type RequestLogout struct {
	AccountId string `json:"accountId"`
}

type ResponseLogout struct {
	Status bool `json:"status"`
}

var Logout = api.IAPI{

	URL: "/user/logout",

	Method: method.POST,

	Event: func(res http.ResponseWriter, req *http.Request) {

		// Bodyの取得
		var body RequestLogout
		err := api.GetBody(req, &body)

		if err != nil {
			// Body取得に失敗した場合
			api.InternalServerError(res)
			return
		}

		_ = t_account_authoricate.Delete(body.AccountId)

		api.Out(res, ResponseLogout{
			Status: true,
		})
	},
}
