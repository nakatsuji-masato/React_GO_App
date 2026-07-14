package t_account_authoricate

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"react_go_app/libs/db"
	"react_go_app/libs/environment"
	"time"
)

var table = db.Table{
	Name:   "t_account_authoricate",
	IDCode: "acna",
	Fields: []db.TableField{
		{
			Name: "account_id",
			Type: "TEXT NOT NULL",
		},
		{
			Name: "uuid",
			Type: "TEXT NOT NULL",
		},
		{
			Name: "token_hash",
			Type: "TEXT NOT NULL",
		},
	},
}

// テーブル作成
func Create() {
	table.Create()
}

type TableData struct {
	AccountId string
	UUID      string
}

// TokenHash生成
func makeTokenHash(UUID string) string {
	hash := sha256.Sum256([]byte(UUID + environment.Env.APHS))
	hashString := hex.EncodeToString(hash[:])
	return hashString
}

// レコード登録
func Insert(data TableData) (string, error) {

	// TokenHashを生成
	tokenHash := makeTokenHash(data.UUID)

	err := db.Insert(table.Name, map[string]interface{}{
		"account_id": data.AccountId,
		"uuid":       data.UUID,
		"token_hash": tokenHash,
	})

	return tokenHash, err
}

// レコード更新
func Update(data TableData) (string, error) {

	// TokenHashを生成
	tokenHash := makeTokenHash(data.UUID)

	updateSQL := `update ` + table.Name + ` set token_hash = ? where account_id = ? and uuid = ?`

	_, err := db.Que(updateSQL, []interface{}{
		tokenHash,
		data.AccountId,
		data.UUID,
	}...)

	return tokenHash, err
}

// レコード保存(Insert / Update)
func Save(data TableData) (string, error) {

	// UUIDのレコードの存在を確認
	res, err := GetOnUUID(data.AccountId, data.UUID)

	if err != nil {
		return "", err
	}

	if res != nil {
		// レコードがある場合は更新
		return Update(data)
	} else {
		// レコードがない場合は作成
		return Insert(data)
	}
}

// レコード取得
func GetList(accountId string) ([]map[string]interface{}, error) {

	selectSQL := `select * from ` + table.Name + ` where account_id = ?`

	res, err := db.Select(selectSQL, []interface{}{
		accountId,
	}...)

	return res, err
}

// レコード詳細取得
func GetOnUUID(accountId string, uuid string) (map[string]interface{}, error) {

	searchSQL := `select * from ` + table.Name + ` where account_id = ? and uuid = ?`

	res, err := db.Select(searchSQL, []interface{}{
		accountId,
		uuid,
	}...)

	if err != nil {
		return nil, err
	}

	if len(res) > 0 {
		return res[0], nil
	} else {
		return nil, nil
	}
}

// トークンチェック
func TokenCheck(uuid string, token string) bool {

	sql := "select token_hash as tokenSalt from " + table.Name + " where uuid = ?"

	res, err := db.Select(sql, []interface{}{
		uuid,
	}...)

	if err != nil {
		fmt.Println(err)
		return false
	}

	if len(res) == 0 {
		return false
	}

	salt := res[0]["tokenSalt"].(string)

	unixNow := time.Now().UnixMilli()

	// 指定時間までさかのぼってトークンの照合チェック
	for i := 0; i < 10000; i++ {
		unix := unixNow - int64(i)

		// ソルト生成
		checkSalt := fmt.Sprintf("%s%d", salt, unix)

		// SHA-256ハッシュを計算
		hash := sha256.Sum256([]byte(checkSalt))

		// バイト配列 → 16進文字列へ変換
		hashString := hex.EncodeToString(hash[:])

		if hashString == token {
			return true
		}
	}

	return false
}

// レコード削除
func Delete(accountId string) error {

	deleteSQL := `delete from ` + table.Name + ` where account_id = ?`

	_, err := db.Que(deleteSQL, []interface{}{
		accountId,
	}...)

	return err
}
