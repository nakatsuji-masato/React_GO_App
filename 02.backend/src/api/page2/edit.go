package page2

import (
	"net/http"
	"react_go_app/libs/api"
	"react_go_app/libs/method"
	"react_go_app/src/validate/page2"

	go_validate "github.com/nakatsuji-masato/go-validate"
)

type RequestDomainEdit struct {
	Identify    string `json:"id"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
}

type ResponseDomainEdit struct {
	Status bool `json:"status"`
}

/** Domain登録・更新 */
var Edit = api.IAPI{

	// URL
	URL: "/page2/edit",

	Method: method.POST,

	Event: func(res http.ResponseWriter, req *http.Request) {

		// Bodyの取得
		var body RequestDomainEdit
		err := api.GetBody(req, &body)

		if err != nil {
			// Body取得に失敗した場合
			api.InternalServerError(res)
			return
		}

		// 検証チェック
		var vres go_validate.ValidateResponse
		if body.Identify == "" {
			vres = page2.ValidateEditInsert.Verify(body)
		} else {
			vres = page2.ValidateEditUpdate.Verify(body)
		}

		if vres.Status == false {
			// 検証チェックエラーがある場合
			api.VerifyError(res, vres.ValidateErrors)
			return
		}

		api.Out(res, ResponseDomainEdit{
			Status: true,
		})
	},
}
