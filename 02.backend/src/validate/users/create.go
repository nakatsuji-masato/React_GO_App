// --------------------------------------------
// (Validate) User Create
// --------------------------------------------

package users

import (
	"fmt"
	"react_go_app/src/db/m_account"

	gv "github.com/nakatsuji-masato/go-validate"
)

var ValidateUserCreate = gv.Validate{
	Rules: gv.ValidateRulesMaps{
		"user": {
			{
				Rule:    gv.Required,
				Message: "user name is empty",
			},
			{
				Rule:    gv.LengthBetween,
				Data:    []interface{}{4, 30},
				Message: "user name is 4-30 character length.",
			},
			{
				Rule: gv.Custom,
				Data: []interface{}{func(value any, postMap map[string]interface{}) bool {
					if value == "" {
						return true
					}

					exists, err := m_account.ExistsOnUser(value.(string))

					if err != nil {
						fmt.Println(err)
						return false
					}

					return !exists
				}},
				Message: "すでに同じユーザー名が登録されている為登録できません",
			},
		},
		"email": {
			{
				Rule:    gv.Required,
				Message: "Email name is empty",
			},
		},
		"password": {
			{
				Rule:    gv.Required,
				Message: "password is empty",
			},
			{
				Rule:    gv.LengthBetween,
				Data:    []interface{}{4, 30},
				Message: "password is 4-30 character length.",
			},
			{
				Rule: gv.Custom,
				Data: []interface{}{func(value any, postMap map[string]interface{}) bool {
					if value == "" {
						return true
					}

					if value != postMap["password2"] {
						return false
					}
					return true
				}},
				Message: "The values ​​of password and password2 do not match.",
			},
		},
	},
}
