package require_redis_abort_signal

import (
	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const bindMethod = "withAbortSignal"

// Methods that return the same client with other options, so an abort signal
// bound earlier in the chain is still bound.
var keepsSignal = map[string]bool{
	"asap":               true,
	"withCommandOptions": true,
	"withTypeMapping":    true,
}

// Methods that send no command: the event emitter and the connection itself.
var sendsNoCommand = map[string]bool{
	"addListener":        true,
	"close":              true,
	"connect":            true,
	"createPool":         true,
	"destroy":            true,
	"disconnect":         true,
	"duplicate":          true,
	"emit":               true,
	"eventNames":         true,
	"getMaxListeners":    true,
	"legacy":             true,
	"listenerCount":      true,
	"listeners":          true,
	"off":                true,
	"on":                 true,
	"once":               true,
	"prependListener":    true,
	"ref":                true,
	"removeAllListeners": true,
	"removeListener":     true,
	"setMaxListeners":    true,
	"unref":              true,
	bindMethod:           true,
}

func buildMissingAbortSignalMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "missingAbortSignal",
		Description: "This redis command has no abort signal, so nothing can cancel the command.",
		Help:        "Call the command on '<client>.withAbortSignal(signal)', or on a const that holds '<client>.withAbortSignal(signal)'.",
	}
}

func isRedisClient(typeChecker *checker.Checker, node *ast.Node) bool {
	t := utils.GetConstrainedTypeAtLocation(typeChecker, node)
	if t == nil {
		return false
	}
	for _, part := range utils.UnionTypeParts(t) {
		if checker.Checker_getPropertyOfType(typeChecker, part, bindMethod) != nil {
			return true
		}
	}
	return false
}

func calledMember(callee *ast.Node) (receiver *ast.Node, name string, ok bool) {
	if ast.IsPropertyAccessExpression(callee) {
		access := callee.AsPropertyAccessExpression()
		return access.Expression, access.Name().Text(), true
	}
	if ast.IsElementAccessExpression(callee) {
		access := callee.AsElementAccessExpression()
		if ast.IsStringLiteralLike(access.ArgumentExpression) {
			return access.Expression, access.ArgumentExpression.Text(), true
		}
		return access.Expression, "", true
	}
	return nil, "", false
}

func hasSignal(typeChecker *checker.Checker, node *ast.Node, seen map[*ast.Node]bool) bool {
	node = ast.SkipOuterExpressions(node, ast.OEKAll)
	if seen[node] {
		return false
	}
	seen[node] = true

	if ast.IsCallExpression(node) {
		receiver, name, ok := calledMember(node.AsCallExpression().Expression)
		if !ok {
			return false
		}
		return name == bindMethod || keepsSignal[name] && hasSignal(typeChecker, receiver, seen)
	}

	if !ast.IsIdentifier(node) {
		return false
	}
	symbol := typeChecker.GetSymbolAtLocation(node)
	if symbol == nil {
		return false
	}
	declaration := symbol.ValueDeclaration()
	if declaration == nil || !ast.IsVariableDeclaration(declaration) || !ast.IsVarConst(declaration) {
		return false
	}
	initializer := declaration.Initializer()
	return initializer != nil && hasSignal(typeChecker, initializer, seen)
}

var RequireRedisAbortSignalRule = rule.Rule{
	Name: "require-redis-abort-signal",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				receiver, name, ok := calledMember(node.AsCallExpression().Expression)
				if !ok || sendsNoCommand[name] || keepsSignal[name] {
					return
				}
				if !isRedisClient(ctx.TypeChecker, receiver) || hasSignal(ctx.TypeChecker, receiver, map[*ast.Node]bool{}) {
					return
				}
				ctx.ReportNode(node, buildMissingAbortSignalMessage())
			},
		}
	},
}
