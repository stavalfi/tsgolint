package no_accessors

import (
	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

func buildAccessorMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "accessor",
		Description: "Accessors are banned: a property read or write that runs code cannot be told apart from a plain field.",
		Help:        "Turn the accessor into a method and call it at every read and write site.",
	}
}

func buildAutoAccessorMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "autoAccessor",
		Description: "`accessor` fields are banned: they declare a getter and a setter.",
		Help:        "Declare a plain field.",
	}
}

// Accessors in a class body or an object literal hold code. A `get`/`set`
// signature in an interface or a type literal only describes a shape.
func hasBody(node *ast.Node) bool {
	parent := node.Parent
	return parent != nil && (ast.IsClassLike(parent) || ast.IsObjectLiteralExpression(parent))
}

var NoAccessorsRule = rule.Rule{
	Name: "no-accessors",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		reportAccessor := func(node *ast.Node) {
			if !hasBody(node) {
				return
			}
			ctx.ReportNode(node.Name(), buildAccessorMessage())
		}
		return rule.RuleListeners{
			ast.KindGetAccessor: reportAccessor,
			ast.KindSetAccessor: reportAccessor,
			ast.KindPropertyDeclaration: func(node *ast.Node) {
				if node.ModifierFlags()&ast.ModifierFlagsAccessor != 0 {
					ctx.ReportNode(node.Name(), buildAutoAccessorMessage())
				}
			},
		}
	},
}
