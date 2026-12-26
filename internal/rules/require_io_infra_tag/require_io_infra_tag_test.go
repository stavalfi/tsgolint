package require_io_infra_tag

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestRequireIoInfraTag(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &RequireIoInfraTagRule, []rule_tester.ValidTestCase{
		// No function-typed parameter.
		{Code: "export function f({ value }: { value: number }): number { return value; }"},
		// A function-typed parameter that is only stored, never called or passed on.
		{Code: "export class A { handler: () => void; constructor({ handler }: { handler: () => void }) { this.handler = handler; } }"},
		// Methods of a class instance parameter are not callbacks.
		{Code: "class Logger { info(message: string): void {} } export function f(logger: Logger): void { logger.info(\"x\"); }"},
		// Tagged with the right mode.
		{Code: "/** @io-infra sync */\nexport function f({ fn }: { fn: () => number }): number { return fn(); }"},
		{Code: "/** @io-infra async */\nexport async function f({ fn }: { fn: () => Promise<number> }): Promise<number> { return await fn(); }"},
		{Code: "/** @io-infra sync,async */\nexport async function f({ a, b }: { a: () => void; b: () => Promise<void> }): Promise<void> { a(); await b(); }"},
		{Code: "/** @io-infra async */\nexport const f = async (params: { fn: () => Promise<void> }): Promise<void> => { await params.fn(); };"},
		{Code: "class A {\n  /** @io-infra sync */\n  run({ fn }: { fn: () => void }): void { fn(); }\n}"},
		// Inline callbacks have no declaration to carry a tag.
		{Code: "export const values = [1].map((value) => new Promise<number>((resolve) => resolve(value)));"},
	}, []rule_tester.InvalidTestCase{
		{
			Code:   "export function f({ fn }: { fn: () => number }): number { return fn(); }",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingTag", Line: 1, Column: 17, EndColumn: 18}},
		},
		{
			// Passing the function on counts as calling it.
			Code:   "declare function retry(params: { fn: () => Promise<void> }): Promise<void>;\nexport async function f({ fn }: { fn: () => Promise<void> }): Promise<void> { await retry({ fn }); }",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingTag", Line: 2}},
		},
		{
			Code:   "export const f = async (params: { fn: () => Promise<void> }): Promise<void> => { await params.fn(); };",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingTag", Line: 1, Column: 14, EndColumn: 15}},
		},
		{
			// A callback inside the body still calls the parameter.
			Code:   "export function f({ fn }: { fn: () => void }): void { setTimeout(() => fn(), 1); }",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingTag"}},
		},
		{
			// A plain function-typed parameter, passed straight on.
			Code:   "export function f(fn: () => void): void { setTimeout(fn, 1); }",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingTag"}},
		},
		{
			// A JSDoc without the tag is not the tag.
			Code:   "/** something */\nexport function f({ fn }: { fn: () => void }): void { fn(); }",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingTag"}},
		},
		{
			Code:   "/** @io-infra async */\nexport function f({ fn }: { fn: () => number }): number { return fn(); }",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "wrongMode", Line: 1, Column: 5, EndColumn: 20}},
			Output: []string{"/** @io-infra sync */\nexport function f({ fn }: { fn: () => number }): number { return fn(); }"},
		},
		{
			Code:   "/** @io-infra async,sync */\nexport function f({ a, b }: { a: () => void; b: () => Promise<void> }): void { a(); void b(); }",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "wrongMode"}},
			Output: []string{"/** @io-infra sync,async */\nexport function f({ a, b }: { a: () => void; b: () => Promise<void> }): void { a(); void b(); }"},
		},
		{
			// A return type that could be anything is both.
			Code:   "/** @io-infra sync */\nexport function f<T>({ fn }: { fn: () => T }): T { return fn(); }",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "wrongMode"}},
			Output: []string{"/** @io-infra sync,async */\nexport function f<T>({ fn }: { fn: () => T }): T { return fn(); }"},
		},
		{
			// A union return that may be a promise is both.
			Code:   "/** @io-infra async */\nexport function f({ fn }: { fn: () => void | Promise<void> }): void { void fn(); }",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "wrongMode"}},
			Output: []string{"/** @io-infra sync,async */\nexport function f({ fn }: { fn: () => void | Promise<void> }): void { void fn(); }"},
		},
		{
			Code:   "/** @io-infra */\nexport function f({ fn }: { fn: () => void }): void { fn(); }",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "wrongMode"}},
			Output: []string{"/** @io-infra sync */\nexport function f({ fn }: { fn: () => void }): void { fn(); }"},
		},
		{
			Code:   "export class A {\n  run({ fn }: { fn?: () => void }): void { fn?.(); }\n}",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingTag", Line: 2, Column: 3, EndColumn: 6}},
		},
		{
			// `fn.call(...)` calls it.
			Code:   "export function f({ fn }: { fn: (this: void) => void }): void { fn.call(undefined); }",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingTag"}},
		},
	})
}
