// --------------------------------------------
// (Validate) Login
// --------------------------------------------

package validate

import (
	gv "github.com/nakatsuji-masato/go-validate"
)

var Login = gv.Validate{
	Rules: gv.ValidateRulesMaps{
		"username": {
			{
				Rule:    gv.Required,
				Message: "user is empty",
			},
			{
				Rule:    gv.LengthBetween,
				Data:    []interface{}{4, 30},
				Message: "user is 4-30 character length.",
			},
		},
		"password": {
			{
				Rule:    gv.Required,
				Message: "pass is empty",
			},
			{
				Rule:    gv.LengthBetween,
				Data:    []interface{}{4, 30},
				Message: "pass is 4-30 character length.",
			},
		},
	},
}
