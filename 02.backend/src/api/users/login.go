// (API) Login
package users

import (
	"net/http"
	"react_go_app/libs/api"
	"react_go_app/libs/method"
	"react_go_app/src/db/m_account"
	"react_go_app/src/db/t_account_authoricate"
	"react_go_app/src/validate/users"
)

// リクエストデータ
type RequestBodyLogin struct {
	Username string `json:"username"`
	Password string `json:"password"`
	UUID     string `json:"uuid"`
}

type ResponseUserData struct {
	Identify  string `json:"identify"`
	User      string `json:"user"`
	Email     string `json:"email"`
	TokenSalt string `json:"tokenSalt"`
}

// 正常系JSON
type ResponseLogin struct {
	Status   bool             `json:"status"`
	UserData ResponseUserData `json:"userData"`
	ErrorNO  string           `json:"errorNo"`
}

// Ligin API
var Login = api.IAPI{

	URL: "/user/login",

	Method: method.POST,

	Event: func(res http.ResponseWriter, req *http.Request) {

		// Bodyの取得
		var body RequestBodyLogin
		err := api.GetBody(req, &body)

		if err != nil {
			// Body取得に失敗した場合
			api.InternalServerError(res)
			return
		}

		// 検証チェック
		vres := users.ValidateLogin.Verify(body)

		if vres.Status == false {
			// 検証チェックエラーがある場合
			api.VerifyError(res, vres.ValidateErrors)
			return
		}

		if body.UUID == "" {
			api.Out(res, ResponseLogin{
				Status: false,
			})
			return
		}

		// ログイン認証
		userData, err := m_account.Login(body.Username, body.Password)

		if err != nil {
			api.Out(res, ResponseLogin{
				Status: false,
			})
			return
		}

		if userData.Identify == "" {
			api.Out(res, ResponseLogin{
				Status: false,
			})
			return
		}

		// ログイン認証情報の保存
		tokenSalt, err := t_account_authoricate.Save(t_account_authoricate.TableData{
			AccountId: userData.Identify,
			UUID:      body.UUID,
		})

		if err != nil {
			api.Out(res, ResponseLogin{
				Status: false,
			})
			return
		}

		// レスポンス
		api.Out(res, ResponseLogin{
			Status: true,
			UserData: ResponseUserData{
				Identify:  userData.Identify,
				User:      body.Username,
				Email:     userData.Email,
				TokenSalt: tokenSalt,
			},
		})
	},
}
