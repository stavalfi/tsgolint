package no_duplicate_type_declaration

import (
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/microsoft/TypeScript/tsc/shim/ast"
	"github.com/microsoft/TypeScript/tsc/shim/checker"
	"github.com/microsoft/TypeScript/tsc/shim/compiler"
	"github.com/microsoft/TypeScript/tsc/shim/scanner"
	"github.com/microsoft/TypeScript/tsc/shim/tspath"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const typeFormat = checker.TypeFormatFlagsNoTruncation | checker.TypeFormatFlagsUseFullyQualifiedType

// One index per program: every named type's fingerprint is computed once, with
// one checker, so union member order and alias naming are the same for every
// declaration being compared. Each later declaration maps to the first
// declaration with the same fingerprint.
type programIndex struct {
	once        sync.Once
	duplicateOf map[*ast.Node]*ast.Node
}

var (
	indexesMu sync.Mutex
	indexes   = map[*compiler.Program]*programIndex{}
)

func indexFor(program *compiler.Program) *programIndex {
	indexesMu.Lock()
	defer indexesMu.Unlock()
	index, ok := indexes[program]
	if !ok {
		index = &programIndex{}
		indexes[program] = index
	}
	return index
}

func isNamedStructuralType(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindInterfaceDeclaration:
		return true
	case ast.KindTypeAliasDeclaration:
		switch node.Type().Kind {
		case ast.KindTypeLiteral, ast.KindIntersectionType, ast.KindMappedType:
			return true
		}
	}
	return false
}

func sourceText(file *ast.SourceFile, node *ast.Node) string {
	r := utils.TrimNodeTextRange(file, node)
	return file.Text()[r.Pos():r.End()]
}

func collectIndexSignatures(c *checker.Checker, file *ast.SourceFile, node *ast.Node, out *[]string) {
	switch node.Kind {
	case ast.KindInterfaceDeclaration, ast.KindTypeLiteral:
		for _, member := range node.Members() {
			if member.Kind != ast.KindIndexSignature {
				continue
			}
			parts := []string{"["}
			if ast.HasSyntacticModifier(member, ast.ModifierFlagsReadonly) {
				parts = append(parts, "readonly ")
			}
			for _, parameter := range member.Parameters() {
				if parameter.Type() != nil {
					parts = append(parts, c.TypeToStringEx(c.GetTypeFromTypeNode(parameter.Type()), nil, typeFormat, nil))
				}
			}
			parts = append(parts, "]:")
			if member.Type() != nil {
				parts = append(parts, c.TypeToStringEx(c.GetTypeFromTypeNode(member.Type()), nil, typeFormat, nil))
			}
			*out = append(*out, strings.Join(parts, ""))
		}
	case ast.KindIntersectionType:
		for _, part := range node.AsIntersectionTypeNode().Types.Nodes {
			collectIndexSignatures(c, file, part, out)
		}
	case ast.KindMappedType:
		*out = append(*out, "mapped:"+sourceText(file, node))
	}
}

func fingerprint(c *checker.Checker, file *ast.SourceFile, node *ast.Node) string {
	symbol := node.Symbol()
	if symbol == nil {
		return ""
	}
	declared := c.GetDeclaredTypeOfSymbol(symbol)
	if declared == nil {
		return ""
	}

	members := []string{}
	for _, property := range c.GetPropertiesOfType(declared) {
		var b strings.Builder
		if checker.Checker_isReadonlySymbol(c, property) {
			b.WriteString("readonly ")
		}
		b.WriteString(property.Name())
		if property.Flags()&ast.SymbolFlagsOptional != 0 {
			b.WriteString("?")
		}
		b.WriteString(":")
		b.WriteString(c.TypeToStringEx(c.GetTypeOfSymbol(property), nil, typeFormat, nil))
		members = append(members, b.String())
	}
	for _, signature := range c.GetSignaturesOfType(declared, checker.SignatureKindCall) {
		members = append(members, "call:"+c.SignatureToStringEx(signature, nil, typeFormat, nil))
	}
	for _, signature := range c.GetSignaturesOfType(declared, checker.SignatureKindConstruct) {
		members = append(members, "new:"+c.SignatureToStringEx(signature, nil, typeFormat, nil))
	}
	structure := node
	if node.Kind == ast.KindTypeAliasDeclaration {
		structure = node.Type()
	}
	collectIndexSignatures(c, file, structure, &members)
	if len(members) == 0 {
		return ""
	}
	slices.Sort(members)

	typeParameters := []string{}
	for _, typeParameter := range node.TypeParameters() {
		typeParameters = append(typeParameters, sourceText(file, typeParameter))
	}
	return "<" + strings.Join(typeParameters, ",") + ">{" + strings.Join(members, ";") + "}"
}

func (index *programIndex) build(program *compiler.Program, c *checker.Checker) {
	index.duplicateOf = map[*ast.Node]*ast.Node{}
	firstByFingerprint := map[string]*ast.Node{}
	for _, file := range program.GetSourceFiles() {
		if file.IsDeclarationFile || program.IsSourceFileFromExternalLibrary(file) {
			continue
		}
		var visit ast.Visitor
		visit = func(node *ast.Node) bool {
			if isNamedStructuralType(node) && node.Symbol() != nil && node.Symbol().Declarations()[0] == node {
				if key := fingerprint(c, file, node); key != "" {
					if first, ok := firstByFingerprint[key]; ok {
						index.duplicateOf[node] = first
					} else {
						firstByFingerprint[key] = node
					}
				}
			}
			node.ForEachChild(visit)
			return false
		}
		file.AsNode().ForEachChild(visit)
	}
}

func location(program *compiler.Program, node *ast.Node) string {
	file := ast.GetSourceFileOfNode(node)
	line := scanner.GetECMALineOfPosition(file, utils.TrimNodeTextRange(file, node).Pos()) + 1
	base := program.GetCurrentDirectory()
	if cwd, err := os.Getwd(); err == nil {
		base = tspath.RootedDirectoryPath(tspath.NormalizePath(cwd))
	}
	path := tspath.ConvertToRelativePath(file.FileName().AsString(), base, tspath.CaseSensitive)
	return path + ":" + strconv.Itoa(line)
}

func buildDuplicateTypeMessage(name string, firstName string, firstLocation string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "duplicateType",
		Description: "Type '" + name + "' has the same structure as '" + firstName + "' (" + firstLocation + ").",
		Help:        "Declare each shape once: reuse '" + firstName + "' instead of '" + name + "'.",
	}
}

var NoDuplicateTypeDeclarationRule = rule.Rule{
	Name: "no-duplicate-type-declaration",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		index := indexFor(ctx.Program)
		index.once.Do(func() { index.build(ctx.Program, ctx.TypeChecker) })

		check := func(node *ast.Node) {
			first, ok := index.duplicateOf[node]
			if !ok {
				return
			}
			ctx.ReportNode(node.Name(), buildDuplicateTypeMessage(node.Name().Text(), first.Name().Text(), location(ctx.Program, first)))
		}
		return rule.RuleListeners{
			ast.KindInterfaceDeclaration: check,
			ast.KindTypeAliasDeclaration: check,
		}
	},
}
