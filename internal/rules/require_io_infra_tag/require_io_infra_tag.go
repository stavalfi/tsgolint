package require_io_infra_tag

import (
	"regexp"
	"strings"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/microsoft/TypeScript/tsc/shim/core"
	"github.com/microsoft/TypeScript/tsc/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildMissingTagMessage(mode string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "missingTag",
		Description: "This function calls a function it receives as a parameter, so it needs `/** @io-infra " + mode + " */`.",
		Help:        "Add `/** @io-infra " + mode + " */` right above the declaration.",
	}
}

func buildWrongModeMessage(found string, mode string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "wrongMode",
		Description: "`@io-infra " + found + "` does not match the functions this one calls: it should be `@io-infra " + mode + "`.",
		Help:        "`sync` when every called parameter function returns a non-thenable, `async` when every one returns a thenable, `sync,async` otherwise.",
	}
}

var ioInfraTag = regexp.MustCompile(`@io-infra(?:[ \t]+([^\s*]+))?`)

var commentRangeNodeFactory = ast.NewNodeFactory(ast.NodeFactoryHooks{})

type modeSet struct {
	sync  bool
	async bool
}

func (m modeSet) String() string {
	switch {
	case m.sync && m.async:
		return "sync,async"
	case m.async:
		return "async"
	default:
		return "sync"
	}
}

func skipOuterExpressionsUp(node *ast.Node) *ast.Node {
	for node.Parent != nil {
		switch node.Parent.Kind {
		case ast.KindParenthesizedExpression, ast.KindNonNullExpression, ast.KindAsExpression, ast.KindSatisfiesExpression:
			node = node.Parent
		default:
			return node
		}
	}
	return node
}

func isArgumentOf(call *ast.Node, node *ast.Node) bool {
	var arguments *ast.NodeList
	switch call.Kind {
	case ast.KindCallExpression:
		arguments = call.AsCallExpression().Arguments
	case ast.KindNewExpression:
		arguments = call.AsNewExpression().Arguments
	default:
		return false
	}
	if arguments == nil {
		return false
	}
	for _, argument := range arguments.Nodes {
		if argument == node {
			return true
		}
		if ast.IsSpreadElement(argument) && argument.AsSpreadElement().Expression == node {
			return true
		}
	}
	return false
}

func calleeOf(call *ast.Node) *ast.Node {
	switch call.Kind {
	case ast.KindCallExpression:
		return call.AsCallExpression().Expression
	case ast.KindNewExpression:
		return call.AsNewExpression().Expression
	}
	return nil
}

// Whether reference — a function value — is called, or handed on to another
// call as an argument (also from inside an object literal argument, which is
// how require-object-params code passes it).
func isCalledOrPassedOn(reference *ast.Node) bool {
	node := skipOuterExpressionsUp(reference)
	parent := node.Parent
	if parent == nil {
		return false
	}
	if calleeOf(parent) == node {
		return true
	}
	// `fn.call(...)`, `fn.apply(...)`, `fn.bind(...)`.
	if ast.IsPropertyAccessExpression(parent) && parent.AsPropertyAccessExpression().Expression == node {
		name := parent.AsPropertyAccessExpression().Name().Text()
		if name == "call" || name == "apply" || name == "bind" {
			access := skipOuterExpressionsUp(parent)
			return access.Parent != nil && calleeOf(access.Parent) == access
		}
		return false
	}
	for {
		switch parent.Kind {
		case ast.KindShorthandPropertyAssignment:
			node = parent.Parent
		case ast.KindPropertyAssignment:
			if parent.AsPropertyAssignment().Initializer != node {
				return false
			}
			node = parent.Parent
		case ast.KindArrayLiteralExpression:
			node = parent
		default:
			return isArgumentOf(parent, node)
		}
		node = skipOuterExpressionsUp(node)
		parent = node.Parent
		if parent == nil {
			return false
		}
	}
}

// Whether reference reads a function value the function received: a parameter
// (or a binding destructured from one), or a property of a parameter's object
// type that is a function itself, as opposed to a method of a class instance.
func isParameterFunction(typeChecker *checker.Checker, function *ast.Node, reference *ast.Node) bool {
	switch reference.Kind {
	case ast.KindIdentifier:
		parent := reference.Parent
		if parent != nil {
			if ast.IsPropertyAccessExpression(parent) && parent.AsPropertyAccessExpression().Name() == reference {
				return false
			}
			if ast.IsPropertyAssignment(parent) && parent.AsPropertyAssignment().Name() == reference {
				return false
			}
		}
		return utils.ReadsParameterOf(typeChecker, reference, function)
	case ast.KindPropertyAccessExpression:
		access := reference.AsPropertyAccessExpression()
		object := access.Expression
		if !ast.IsIdentifier(object) {
			return false
		}
		symbol := typeChecker.GetSymbolAtLocation(object)
		if symbol == nil || symbol.ValueDeclaration() == nil || symbol.ValueDeclaration().Kind != ast.KindParameter || symbol.ValueDeclaration().Parent != function {
			return false
		}
		property := typeChecker.GetSymbolAtLocation(access.Name())
		if property == nil {
			return false
		}
		if property.Flags()&ast.SymbolFlagsProperty != 0 {
			return true
		}
		for _, declaration := range property.Declarations() {
			if declaration.Parent != nil && ast.IsTypeLiteralNode(declaration.Parent) {
				return true
			}
		}
		return false
	}
	return false
}

// The modes of the functions reference can hold: `async` for a signature that
// returns a thenable, `sync` for one that does not, both for `any`, `unknown`
// and an unconstrained type parameter.
// ok is false when reference is not a function value at all.
func modesOf(typeChecker *checker.Checker, reference *ast.Node) (modes modeSet, ok bool) {
	t := utils.GetConstrainedTypeAtLocation(typeChecker, reference)
	for _, part := range utils.UnionTypeParts(t) {
		if part.Flags()&checker.TypeFlagsNullable != 0 {
			continue
		}
		for _, signature := range utils.GetCallSignatures(typeChecker, checker.Checker_getApparentType(typeChecker, part)) {
			ok = true
			returnType := checker.Checker_getReturnTypeOfSignature(typeChecker, signature)
			if constraint := checker.Checker_getBaseConstraintOfType(typeChecker, returnType); constraint != nil {
				returnType = constraint
			}
			for _, returnPart := range utils.UnionTypeParts(returnType) {
				switch {
				case returnPart.Flags()&(checker.TypeFlagsAnyOrUnknown|checker.TypeFlagsInstantiable) != 0:
					modes.sync = true
					modes.async = true
				case utils.IsThenableType(typeChecker, reference, returnPart):
					modes.async = true
				default:
					modes.sync = true
				}
			}
		}
	}
	return modes, ok
}

// The node whose leading JSDoc documents function, and the name to report on.
// Inline callbacks (`items.map((x) => ...)`) have neither and are skipped.
func docHostOf(function *ast.Node) (host *ast.Node, name *ast.Node) {
	switch function.Kind {
	case ast.KindFunctionDeclaration, ast.KindMethodDeclaration:
		return function, function.Name()
	case ast.KindConstructor:
		return function, function
	case ast.KindArrowFunction, ast.KindFunctionExpression:
		node := function
		for node.Parent != nil && ast.IsParenthesizedExpression(node.Parent) {
			node = node.Parent
		}
		parent := node.Parent
		if parent == nil {
			return nil, nil
		}
		switch parent.Kind {
		case ast.KindVariableDeclaration:
			if parent.AsVariableDeclaration().Initializer != node {
				return nil, nil
			}
			list := parent.Parent
			if list != nil && list.Parent != nil && ast.IsVariableStatement(list.Parent) && len(list.AsVariableDeclarationList().Declarations.Nodes) == 1 {
				return list.Parent, parent.Name()
			}
			return parent, parent.Name()
		case ast.KindPropertyDeclaration:
			if parent.AsPropertyDeclaration().Initializer != node {
				return nil, nil
			}
			return parent, parent.Name()
		case ast.KindPropertyAssignment:
			if parent.AsPropertyAssignment().Initializer != node {
				return nil, nil
			}
			return parent, parent.Name()
		case ast.KindExportAssignment:
			return parent, function
		}
	}
	return nil, nil
}

// The last `/** ... */` directly above host, as a range.
func leadingJSDoc(text string, host *ast.Node) (core.TextRange, bool) {
	var found core.TextRange
	ok := false
	for commentRange := range scanner.GetLeadingCommentRanges(commentRangeNodeFactory, text, host.Pos()) {
		if strings.HasPrefix(text[commentRange.Pos():commentRange.End()], "/**") {
			found = core.NewTextRange(commentRange.Pos(), commentRange.End())
			ok = true
		}
	}
	return found, ok
}

func bodyOf(function *ast.Node) *ast.Node {
	switch function.Kind {
	case ast.KindFunctionDeclaration:
		return function.AsFunctionDeclaration().Body
	case ast.KindMethodDeclaration:
		return function.AsMethodDeclaration().Body
	case ast.KindConstructor:
		return function.AsConstructorDeclaration().Body
	case ast.KindArrowFunction:
		return function.AsArrowFunction().Body
	case ast.KindFunctionExpression:
		return function.AsFunctionExpression().Body
	}
	return nil
}

var RequireIoInfraTagRule = rule.Rule{
	Name: "require-io-infra-tag",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		text := ctx.SourceFile.Text()

		check := func(function *ast.Node) {
			body := bodyOf(function)
			if body == nil {
				return
			}
			host, name := docHostOf(function)
			if host == nil {
				return
			}

			modes := modeSet{}
			found := false
			var visit func(node *ast.Node) bool
			visit = func(node *ast.Node) bool {
				if (ast.IsIdentifier(node) || ast.IsPropertyAccessExpression(node)) &&
					isParameterFunction(ctx.TypeChecker, function, node) &&
					isCalledOrPassedOn(node) {
					if referenceModes, ok := modesOf(ctx.TypeChecker, node); ok {
						found = true
						modes.sync = modes.sync || referenceModes.sync
						modes.async = modes.async || referenceModes.async
					}
				}
				node.ForEachChild(visit)
				return false
			}
			visit(body)
			if !found {
				return
			}
			mode := modes.String()

			jsdoc, hasJSDoc := leadingJSDoc(text, host)
			if hasJSDoc {
				comment := text[jsdoc.Pos():jsdoc.End()]
				if match := ioInfraTag.FindStringSubmatchIndex(comment); match != nil {
					if match[2] >= 0 && comment[match[2]:match[3]] == mode {
						return
					}
					foundMode := ""
					var fixRange core.TextRange
					if match[2] >= 0 {
						foundMode = comment[match[2]:match[3]]
						fixRange = core.NewTextRange(jsdoc.Pos()+match[2], jsdoc.Pos()+match[3])
					} else {
						fixRange = core.NewTextRange(jsdoc.Pos()+match[1], jsdoc.Pos()+match[1])
					}
					replacement := mode
					if match[2] < 0 {
						replacement = " " + mode
					}
					ctx.ReportDiagnosticWithFixes(rule.RuleDiagnostic{
						Range:      core.NewTextRange(jsdoc.Pos()+match[0], jsdoc.Pos()+match[1]),
						RuleName:   "require-io-infra-tag",
						Message:    buildWrongModeMessage(foundMode, mode),
						SourceFile: ctx.SourceFile,
					}, func() []rule.RuleFix {
						return []rule.RuleFix{rule.RuleFixReplaceRange(fixRange, replacement)}
					})
					return
				}
			}
			ctx.ReportNode(name, buildMissingTagMessage(mode))
		}

		return rule.RuleListeners{
			ast.KindFunctionDeclaration: check,
			ast.KindMethodDeclaration:   check,
			ast.KindConstructor:         check,
			ast.KindArrowFunction:       check,
			ast.KindFunctionExpression:  check,
		}
	},
}
