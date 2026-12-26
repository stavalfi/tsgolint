package no_typeof_type

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoTypeofType(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoTypeofTypeRule, []rule_tester.ValidTestCase{
		{Code: `
declare const value: unknown;
export const isText = typeof value === "string";
    `},
		{Code: `
interface User { name: string }
export const user: User = { name: "a" };
    `},
		{Code: `
declare const value: unknown;
export const kind: string = typeof value;
    `},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
const user = { name: "a" };
export type User = typeof user;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "typeofType", Line: 3, Column: 20, EndLine: 3, EndColumn: 31},
			},
		},
		{
			Code: `
declare function make(): { id: number };
export type Made = ReturnType<typeof make>;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "typeofType", Line: 3, Column: 31, EndLine: 3, EndColumn: 42},
			},
		},
		{
			Code: `
const schema = { a: 1 };
export class Holder { public inputSchema: typeof schema = schema; }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "typeofType", Line: 3, Column: 43, EndLine: 3, EndColumn: 56},
			},
		},
		{
			Code: `
const a = 1;
const b = "x";
export type Pair = [typeof a, typeof b | null];
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "typeofType", Line: 4, Column: 21, EndLine: 4, EndColumn: 29},
				{MessageId: "typeofType", Line: 4, Column: 31, EndLine: 4, EndColumn: 39},
			},
		},
		{
			Code: `
const modes = { fast: 1, slow: 2 };
export type Mode = keyof typeof modes;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "typeofType", Line: 3, Column: 26, EndLine: 3, EndColumn: 38},
			},
		},
	})
}
