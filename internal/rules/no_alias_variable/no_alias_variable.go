package no_alias_variable

import (
	"strings"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

type BannedFunction struct {
	Name    string `json:"name"`
	Package string `json:"package"`
}

type NoAliasVariableOptions struct {
	BanFunctions []BannedFunction `json:"banFunctions"`
}

func buildAliasVariableMessage(name string, source string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "aliasVariable",
		Description: "'" + name + "' is only another name for '" + source + "'.",
		Help:        "Please write '" + source + "' in full in every place. Splitting the source into aliases blocks code analysis tools from understanding exactly what we do with the source.",
	}
}

func unwrap(node *ast.Node) *ast.Node {
	return ast.SkipOuterExpressions(node, ast.OEKAll)
}

var NoAliasVariableRule = rule.Rule{
	Name: "no-alias-variable",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[NoAliasVariableOptions](options, "no-alias-variable")

		isBannedCall := func(callee *ast.Node) bool {
			if !ast.IsPropertyAccessExpression(callee) {
				return false
			}
			name := callee.Name().Text()
			symbol := ctx.TypeChecker.GetSymbolAtLocation(callee.Name())
			for _, banned := range opts.BanFunctions {
				specifier := utils.TypeOrValueSpecifier{
					From:    utils.TypeOrValueSpecifierFromPackage,
					Name:    []string{banned.Name},
					Package: banned.Package,
				}
				if utils.SymbolMatchesSpecifierNameAndSource(symbol, name, specifier, ctx.Program) {
					return true
				}
			}
			return false
		}

		// Whether the function around the variable writes to the symbol, so that
		// reading the path again can give another value.
		isWritten := func(from *ast.Node, symbol *ast.Symbol) bool {
			scope := ast.GetContainingFunction(from)
			if scope == nil {
				scope = ctx.SourceFile.AsNode()
			}
			found := false
			var walk ast.Visitor
			walk = func(node *ast.Node) bool {
				if found {
					return true
				}
				var name *ast.Node
				if ast.IsPropertyAccessExpression(node) {
					name = node.Name()
				} else if ast.IsIdentifier(node) {
					name = node
				}
				if name != nil && (ast.IsAssignmentTarget(node) || ast.IsDeleteExpression(node.Parent)) &&
					ctx.TypeChecker.GetSymbolAtLocation(name) == symbol {
					found = true
					return true
				}
				return node.ForEachChild(walk)
			}
			scope.ForEachChild(walk)
			return found
		}

		isStableRoot := func(root *ast.Node) bool {
			if root.Kind == ast.KindThisKeyword || root.Kind == ast.KindSuperKeyword {
				return true
			}
			if !ast.IsIdentifier(root) {
				return false
			}
			symbol := ctx.TypeChecker.GetSymbolAtLocation(root)
			if symbol == nil {
				return false
			}
			declaration := symbol.ValueDeclaration()
			if declaration != nil {
				variable := declaration
				for ast.IsBindingElement(variable) {
					variable = variable.Parent.Parent
				}
				if ast.IsVariableDeclaration(variable) && ast.IsVariableDeclarationList(variable.Parent) && !ast.IsVarConstLike(variable) {
					return false
				}
			}
			return !isWritten(root, symbol)
		}

		isAlias := func(initializer *ast.Node) bool {
			current := unwrap(initializer)
			if !ast.IsPropertyAccessExpression(current) && !ast.IsCallExpression(current) {
				return false
			}
			for {
				switch {
				case ast.IsCallExpression(current):
					callee := unwrap(current.Expression())
					if !isBannedCall(callee) {
						return false
					}
					current = unwrap(callee.Expression())
				case ast.IsPropertyAccessExpression(current):
					symbol := ctx.TypeChecker.GetSymbolAtLocation(current.Name())
					if symbol != nil && isWritten(current, symbol) {
						return false
					}
					current = unwrap(current.Expression())
				default:
					return isStableRoot(current)
				}
			}
		}

		return rule.RuleListeners{
			ast.KindVariableDeclaration: func(node *ast.Node) {
				if node.Initializer() == nil || !ast.IsIdentifier(node.Name()) || !ast.IsVarConst(node) || !isAlias(node.Initializer()) {
					return
				}
				textRange := utils.TrimNodeTextRange(ctx.SourceFile, node.Initializer())
				source := ctx.SourceFile.Text()[textRange.Pos():textRange.End()]
				ctx.ReportNode(node.Name(), buildAliasVariableMessage(node.Name().Text(), strings.Join(strings.Fields(source), " ")))
			},
		}
	},
}
