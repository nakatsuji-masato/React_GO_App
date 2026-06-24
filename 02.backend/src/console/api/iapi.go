package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type Method string

const (
	GET    Method = "GET"
	POST   Method = "POST"
	PUT    Method = "PUT"
	DELETE Method = "DELETE"
)

type IAPI struct {
	URL           string
	Method        Method
	Authorization bool
	Event         func(res http.ResponseWriter, req *http.Request)
}

// 正常系(認証チェックエラー)JSON
type APIResponseVerifyError struct {
	Status         bool                `json:"status"`
	ValidateErrors map[string][]string `json:"validateErrors"`
}

// Bodyデータの取得
func GetBody(req *http.Request, v any) error {

	err := json.NewDecoder(req.Body).Decode(&v)
	if err != nil {
		fmt.Println(err)
		return err
	}
	// 必ずクローズ
	defer req.Body.Close()

	return nil
}

func GetQueryInt(req *http.Request, target string) int {
	value, _ := strconv.Atoi(req.URL.Query().Get(target))
	return value
}

func GetQueryString(req *http.Request, target string) string {
	return req.URL.Query().Get(target)
}

// JSONレスポンス応答
func Out(res http.ResponseWriter, out any) {
	data, _ := json.Marshal(out)
	res.Header().Set("Content-Type", "text/json")
	res.Write(data)
}

// 検証チェックエラー返却
func VerifyError(res http.ResponseWriter, ValidateErrors map[string][]string) {
	Out(res, APIResponseVerifyError{
		Status:         false,
		ValidateErrors: ValidateErrors,
	})
}

func InternalServerError(res http.ResponseWriter) {
	http.Error(res, "Internal Server Error", http.StatusInternalServerError)
}

func BadRequest(res http.ResponseWriter) {
	http.Error(res, "Bad Request", http.StatusBadRequest)
}
