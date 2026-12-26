package no_accessors

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoAccessors(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoAccessorsRule, []rule_tester.ValidTestCase{
		{Code: "class A { value = 1; read(): number { return this.value; } }"},
		{Code: "const a = { value: 1, read(): number { return 1; } };"},
		{Code: "interface A { get value(): number; set value(next: number); }"},
		{Code: "type A = { get value(): number };"},
	}, []rule_tester.InvalidTestCase{
		{
			Code:   "class A { get value(): number { return 1; } }",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "accessor", Line: 1, Column: 15, EndColumn: 20}},
		},
		{
			Code:   "class A { set value(next: number) {} }",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "accessor", Line: 1, Column: 15, EndColumn: 20}},
		},
		{
			Code:   "class A { static get value(): number { return 1; } }",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "accessor"}},
		},
		{
			Code:   "const a = { get value(): number { return 1; }, set value(next: number) {} };",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "accessor"}, {MessageId: "accessor"}},
		},
		{
			Code:   "const A = class { get value(): number { return 1; } };",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "accessor"}},
		},
		{
			Code:   "class A { accessor value = 1; }",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "autoAccessor", Line: 1, Column: 20, EndColumn: 25}},
		},
	})
}
