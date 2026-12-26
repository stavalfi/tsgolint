package no_dynamic_member_call

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoDynamicMemberCall(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoDynamicMemberCallRule, []rule_tester.ValidTestCase{
		{Code: "declare const a: { b: { c(): void } }; a.b.c();"},
		{Code: "declare const a: { k: { c(): void } }; a[\"k\"].c();"},
		{Code: "declare const a: { k: { c(): void } }; const key = \"k\"; a[key].c();"},
		{Code: "declare const list: Array<() => void>; list[0]();"},
		{Code: "declare const resource: AsyncDisposable; resource[Symbol.asyncDispose]();"},
		{Code: "enum Key { A = \"a\", B = \"b\" } declare const a: Record<Key, () => void>; a[Key.A]();"},
		{Code: "declare const a: Record<string, number>; declare const b: string; const value = a[b];"},
		{Code: "declare const make: (key: string) => { run(): void }; declare const b: string; make(b).run();"},
		{Code: "declare const a: { k: new () => object }; new a[\"k\"]();"},
	}, []rule_tester.InvalidTestCase{
		{
			Code:   "declare const a: Record<string, { c(): void }>; declare const b: string; a[b].c();",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "dynamicMemberCall", Line: 1, Column: 74, EndColumn: 78}},
		},
		{
			Code:   "declare const a: { x(): void; y(): void }; declare const b: \"x\" | \"y\"; a[b]();",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "dynamicMemberCall", Line: 1, Column: 72, EndColumn: 76}},
		},
		{
			Code:   "declare const list: Array<() => void>; declare const i: number; list[i]();",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "dynamicMemberCall", Line: 1, Column: 65, EndColumn: 72}},
		},
		{
			Code:   "declare const a: Record<string, new () => object>; declare const b: string; new a[b]();",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "dynamicMemberCall", Line: 1, Column: 81, EndColumn: 85}},
		},
		{
			Code:   "declare const a: Record<string, { c?: () => void }>; declare const b: string; (a[b]!).c?.();",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "dynamicMemberCall", Line: 1, Column: 80, EndColumn: 84}},
		},
	})
}
