/**
 * Table
 * m_account
 */
package m_account

import (
	"crypto/sha256"
	"encoding/hex"
	"react_go_app/libs/db"
	"react_go_app/libs/environment"
)

var table = db.Table{
	Name:   "m_account",
	IDCode: "acn",
	Master: true,
	Fields: []db.TableField{
		{
			Name: "user",
			Type: "TEXT NOT NULL",
		},
		{
			Name: "pass_hash",
			Type: "TEXT NOT NULL",
		},
		{
			Name: "email",
			Type: "TEXT",
		},
	},
}

// テーブル作成
func Create() {
	table.Create()
}

type TableData struct {
	User     string
	Password string
	Email    string
}

// パスワードハッシュ変換
func getPassHash(password string) string {
	hash := sha256.Sum256([]byte(password + environment.Env.APHS))
	hashString := hex.EncodeToString(hash[:])
	return hashString
}

// レコード登録
func Insert(data TableData) (string, error) {

	identify, err := table.MakeIdentify()

	if err != nil {
		return "", err
	}

	// パスワードをハッシュに変換
	passHash := getPassHash(data.Password)

	err = db.Insert(table.Name, map[string]interface{}{
		"identify":  identify,
		"user":      data.User,
		"pass_hash": passHash,
		"email":     data.Email,
	})

	return identify, err
}

// レコード更新
func Update(identify string, data TableData) error {

	if data.Password != "" {
		// パスワードがある場合

		// パスワードをハッシュに変換
		passHash := getPassHash(data.Password)

		return db.Update(table.Name, identify, map[string]interface{}{
			"user":      data.User,
			"pass_hash": passHash,
			"email":     data.Email,
		})
	} else {
		// パスワードがない場合
		return db.Update(table.Name, identify, map[string]interface{}{
			"user":  data.User,
			"email": data.Email,
		})
	}

}

type ResponseListData struct {
	Identify string `json:"identify"`
	User     string `json:"user"`
	Email    string `json:"email"`
	CreateDt string `json:"createDt"`
}

type ResponseData struct {
	Identify string `json:"identify"`
	User     string `json:"user"`
	Email    string `json:"email"`
	CreateDt string `json:"createDt"`
	UpdateDt string `json:"updateDt"`
}

// レコード取得
func GetList() ([]ResponseListData, error) {
	list, err := table.GetList()

	if err != nil {
		return nil, err
	}

	var res []ResponseListData
	for i := range list {
		l_ := list[i]
		res = append(res, ResponseListData{
			Identify: l_["identify"].(string),
			User:     l_["user"].(string),
			Email:    l_["email"].(string),
			CreateDt: l_["create_dt"].(string),
		})
	}

	return res, err
}

// レコード詳細取得
func GetOnID(identify string) (ResponseData, error) {
	data, err := table.GetOnId(identify)

	if err != nil {
		return ResponseData{}, err
	}

	res := ResponseData{
		Identify: data["identify"].(string),
		User:     data["user"].(string),
		Email:    data["email"].(string),
		CreateDt: data["create_dt"].(string),
		UpdateDt: data["update_dt"].(string),
	}

	return res, err
}

func ExistsOnUser(user string) (bool, error) {
	res, err := db.Select(
		"select count(*) as count from "+table.Name+" where user = ?",
		[]interface{}{user}...,
	)

	if err != nil {
		return false, err
	}

	count := res[0]["count"].(int64)

	if count > 0 {
		return true, nil
	}

	return false, nil
}

// レコード削除
func Delete(identify string) error {
	return table.Delete(identify)
}

type LoginData struct {
	Identify string
	User     string
	Email    string
}

// ログイン認証
func Login(username string, password string) (LoginData, error) {

	passhash := getPassHash(password)

	searchSQL := `select identify, email from ` + table.Name + ` where user = ? and pass_hash = ?`

	res, err := db.Select(searchSQL, []interface{}{
		username,
		passhash,
	}...)

	if err != nil {
		return LoginData{}, err
	}

	if len(res) == 0 {
		return LoginData{}, nil
	}

	return LoginData{
		Identify: res[0]["identify"].(string),
		User:     username,
		Email:    res[0]["email"].(string),
	}, nil
}
