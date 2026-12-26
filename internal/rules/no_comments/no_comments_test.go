package no_comments

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoComments(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoCommentsRule, []rule_tester.ValidTestCase{
		{Code: "const value = 1;\n"},
		// Directives the tools need in order to work stay.
		{Code: "// oxlint-disable-next-line no-console\nconst value = 1;\n"},
		{Code: "// @ts-expect-error\nconst value = 1;\n"},
		{Code: "/// <reference types=\"node\" />\nconst value = 1;\n"},
	}, []rule_tester.InvalidTestCase{
		{
			Code:   "// explains the next line\nconst value = 1;\n",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "comment"}},
			Output: []string{"const value = 1;\n"},
		},
		{
			Code:   "const value = 1; // trailing\n",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "comment"}},
			Output: []string{"const value = 1;\n"},
		},
		{
			Code:   "/* a block */\nconst value = 1;\n",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "comment"}},
			Output: []string{"const value = 1;\n"},
		},
		{
			// Consecutive comment lines report once, as one run.
			Code:   "// first\n// second\nconst value = 1;\n",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "comment"}},
			Output: []string{"const value = 1;\n"},
		},
		{
			// A comment after the last statement is still trivia of the file.
			Code:   "const value = 1;\n// dangling\n",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "comment"}},
			Output: []string{"const value = 1;\n"},
		},
	})
}

func TestNoCommentsInEmptyBlock(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoCommentsRule, []rule_tester.ValidTestCase{
		// The scan must never start inside a string and read its contents as a comment.
		{Code: "export const path = \"//example.com\";\n"},
		{Code: "export const block = \"/* not a comment */\";\n"},
	}, []rule_tester.InvalidTestCase{
		{
			// A comment that is a block's whole body sits between two tokens of
			// the same node, so no child's position reaches it.
			Code:   "export function f(): void {\n  // Intentionally empty.\n}\n",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "comment"}},
			Output: []string{"export function f(): void {\n}\n"},
		},
		{
			Code:   "export function f(): void {\n  // Intentionally\n  // empty.\n}\n",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "comment"}},
			Output: []string{"export function f(): void {\n}\n"},
		},
	})
}

func TestNoCommentsIoInfraTag(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoCommentsRule, []rule_tester.ValidTestCase{
		// A JSDoc whose only content is the require-io-infra-tag tag stays.
		{Code: "/** @io-infra async */\nexport function f(): void {}\n"},
		{Code: "/** @io-infra sync,async */\nexport function f(): void {}\n"},
		{Code: "/**\n * @io-infra sync\n */\nexport function f(): void {}\n"},
		{Code: "export class A {\n  /** @io-infra async */\n  m(): void {}\n}\n"},
	}, []rule_tester.InvalidTestCase{
		{
			// Any other text in the JSDoc makes it an ordinary comment.
			Code:   "/** @io-infra async runs the callback */\nexport function f(): void {}\n",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "comment"}},
			Output: []string{"export function f(): void {}\n"},
		},
		{
			Code:   "/**\n * Runs the callback.\n * @io-infra async\n */\nexport function f(): void {}\n",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "comment"}},
			Output: []string{"export function f(): void {}\n"},
		},
		{
			// Only a JSDoc carries the tag; a line or plain block comment does not.
			Code:   "// @io-infra async\nexport function f(): void {}\n",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "comment"}},
			Output: []string{"export function f(): void {}\n"},
		},
		{
			Code:   "/* @io-infra async */\nexport function f(): void {}\n",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "comment"}},
			Output: []string{"export function f(): void {}\n"},
		},
	})
}
