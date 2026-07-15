package users

import (
	"net/http"
	"react_go_app/libs/api"
	"react_go_app/libs/method"
	"react_go_app/src/db/m_account"
	"react_go_app/src/validate/users"
)

type RequestCreate struct {
	User      string `json:"user"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	Password2 string `json:"password2"`
}

type ResponseCreate struct {
	Status bool `json:"status"`
}

// ユーザー登録処理
var UserCreate = api.IAPI{

	// URL
	URL: "/user/create",

	Method: method.POST,

	Event: func(res http.ResponseWriter, req *http.Request) {

		// Bodyの取得
		var body RequestCreate
		err := api.GetBody(req, &body)

		if err != nil {
			// Body取得に失敗した場合
			api.InternalServerError(res)
			return
		}

		// 検証チェック
		vres := users.ValidateUserCreate.Verify(body)

		if vres.Status == false {
			// 検証チェックエラーがある場合
			api.VerifyError(res, vres.ValidateErrors)
			return
		}

		// レコード登録
		_, err = m_account.Insert(m_account.TableData{
			User:     body.User,
			Email:    body.Email,
			Password: body.Password,
		})

		if err != nil {
			// 登録エラーがある場合
			api.VerifyError(res, vres.ValidateErrors)
			return
		}

		api.Out(res, ResponseCreate{
			Status: true,
		})
	},
}
