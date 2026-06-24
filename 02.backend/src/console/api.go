package console

import (
	"net/http"
	"react_go_app/src/core/environment"
	"react_go_app/src/db2/tables/t_account_authoricate"
)

func ConsoleAPI(res http.ResponseWriter, req *http.Request) {

	url := string(req.URL.Path[len(environment.Env.Console.API):])

	//	fmt.Println(len(APIList))
	for i := 0; i < len(APIList); i++ {
		api_ := APIList[i]
		if url != api_.URL {
			continue
		}
		if req.Method != string(api_.Method) {
			continue
		}

		if api_.Authorization == true {
			// 認証APIの場合

			// リクエストヘッダーからUUIDとトークンの存在を確認
			// 無ければAPIアクセスをブロック
			uuid := req.Header.Get("Uuid")
			token := req.Header.Get("Authorization")
			if token == "" || uuid == "" {
				continue
			}

			if t_account_authoricate.TokenCheck(uuid, token) == false {
				// トークン照合チェックをして、falseの場合はAPIアクセスをブロック
				continue
			}
		}

		res.Header().Set("Content-Type", "text/json")
		api_.Event(res, req)
		return
	}

	res.WriteHeader(http.StatusBadRequest)
}
