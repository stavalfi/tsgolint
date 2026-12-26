package no_dynamic_member_call

import (
	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

func buildDynamicMemberCallMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "dynamicMemberCall",
		Description: "A call through a computed member whose key is not one literal cannot be resolved to one declaration.",
		Help:        "Call the member by name, or use a key whose type is a single string, number or unique symbol literal.",
	}
}

// A key type that names exactly one member: a single string, number or
// unique symbol literal. A union of literals, `string` or `number` names
// several members, so the callee is not one declaration.
func isSingleLiteralKey(t *checker.Type) bool {
	return t.Flags()&(checker.TypeFlagsStringLiteral|checker.TypeFlagsNumberLiteral|checker.TypeFlagsUniqueESSymbol) != 0
}

func skipOuterExpressions(node *ast.Node) *ast.Node {
	for {
		switch node.Kind {
		case ast.KindParenthesizedExpression:
			node = node.AsParenthesizedExpression().Expression
		case ast.KindNonNullExpression:
			node = node.AsNonNullExpression().Expression
		case ast.KindAsExpression:
			node = node.AsAsExpression().Expression
		case ast.KindSatisfiesExpression:
			node = node.AsSatisfiesExpression().Expression
		default:
			return node
		}
	}
}

// The first element access in callee's member chain whose argument is not a
// single literal key. The walk stops at the first call, since that call is a
// callee of its own and is checked on its own.
func dynamicElementAccess(typeChecker *checker.Checker, callee *ast.Node) *ast.Node {
	node := skipOuterExpressions(callee)
	for {
		switch node.Kind {
		case ast.KindPropertyAccessExpression:
			node = skipOuterExpressions(node.AsPropertyAccessExpression().Expression)
		case ast.KindElementAccessExpression:
			access := node.AsElementAccessExpression()
			if !isSingleLiteralKey(typeChecker.GetTypeAtLocation(access.ArgumentExpression)) {
				return node
			}
			node = skipOuterExpressions(access.Expression)
		default:
			return nil
		}
	}
}

var NoDynamicMemberCallRule = rule.Rule{
	Name: "no-dynamic-member-call",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		check := func(callee *ast.Node) {
			if access := dynamicElementAccess(ctx.TypeChecker, callee); access != nil {
				ctx.ReportNode(access, buildDynamicMemberCallMessage())
			}
		}
		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				check(node.AsCallExpression().Expression)
			},
			ast.KindNewExpression: func(node *ast.Node) {
				check(node.AsNewExpression().Expression)
			},
		}
	},
}
