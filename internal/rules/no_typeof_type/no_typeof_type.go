package no_typeof_type

import (
	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

func buildTypeofTypeMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "typeofType",
		Description: "`typeof X` in a type position is banned: it derives a type from a value instead of naming the type once.",
		Help:        "Declare the shape as a named type (interface or type alias) and reference that name; type the value with it.",
	}
}

var NoTypeofTypeRule = rule.Rule{
	Name: "no-typeof-type",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindTypeQuery: func(node *ast.Node) {
				ctx.ReportNode(node, buildTypeofTypeMessage())
			},
		}
	},
}
