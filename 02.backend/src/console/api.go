package console

import (
	"net/http"
	"react_go_app/src/core/environment"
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
			uuid := req.Header.Get("Uuid")
			token := req.Header.Get("Authorization")
			if token == "" || uuid == "" {
				continue
			}
		}

		res.Header().Set("Content-Type", "text/json")
		api_.Event(res, req)
		return
	}

	res.WriteHeader(http.StatusBadRequest)
}
