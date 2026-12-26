package no_tagged_template

import (
	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

func buildTaggedTemplateMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "taggedTemplate",
		Description: "Tagged templates are banned.",
		Help:        "Call the function the tag names with explicit arguments.",
	}
}

// `String.raw` has its own rule, no-string-raw, which also rewrites it.
func isStringRawTag(tag *ast.Node) bool {
	if !ast.IsPropertyAccessExpression(tag) {
		return false
	}
	access := tag.AsPropertyAccessExpression()
	return ast.IsIdentifier(access.Expression) &&
		access.Expression.Text() == "String" &&
		access.Name().Text() == "raw"
}

var NoTaggedTemplateRule = rule.Rule{
	Name: "no-tagged-template",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindTaggedTemplateExpression: func(node *ast.Node) {
				if isStringRawTag(node.AsTaggedTemplateExpression().Tag) {
					return
				}
				ctx.ReportNode(node, buildTaggedTemplateMessage())
			},
		}
	},
}
