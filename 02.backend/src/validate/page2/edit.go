// --------------------------------------------
// (Validate) Page2 Edit
// --------------------------------------------

package page2

import (
	gv "github.com/nakatsuji-masato/go-validate"
)

var ValidateEditInsert = gv.Validate{
	Rules: gv.ValidateRulesMaps{
		"name": {
			{
				Rule:    gv.Required,
				Message: "name is empty",
			},
		},
		"code": {
			{
				Rule:    gv.Required,
				Message: "code is empty.",
			},
		},
	},
}

var ValidateEditUpdate = gv.Validate{
	Rules: gv.ValidateRulesMaps{
		"name": {
			{
				Rule:    gv.Required,
				Message: "name is empty",
			},
		},
		"code": {
			{
				Rule:    gv.Required,
				Message: "code is empty.",
			},
		},
	},
}
