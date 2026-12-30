package no_alias_variable

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

const redisModule = `
declare module "@redis/client" {
  export class RedisClient {
    withAbortSignal(signal: AbortSignal): RedisClient;
    duplicate(): RedisClient;
    get(key: string): Promise<string>;
  }
}
`

const useRedis = redisModule + `
declare const connection: { readonly client: import("@redis/client").RedisClient };
declare const signal: AbortSignal;
`

func TestNoAliasVariable(t *testing.T) {
	t.Parallel()
	options := rule_tester.OptionsFromJSON[NoAliasVariableOptions](`{"banFunctions": [{"package": "@redis/client", "name": "withAbortSignal"}]}`)
	alias := []rule_tester.InvalidTestCaseError{{MessageId: "aliasVariable"}}
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoAliasVariableRule, []rule_tester.ValidTestCase{
		{Code: `const x = { a: { b: 1 } }; console.log(x.a.b, x.a.b);`},
		{Code: `declare const x: { a(): string }; const y = x.a();`},
		{Code: `declare const x: { a: { b(): Promise<string> } }; async function run() { const y = await x.a.b(); }`},
		{Code: `declare const x: { a(): { b: string } }; const y = x.a().b;`},
		{Code: `declare const x: { a?: string }; const y = x.a ?? "b";`},
		{Code: `const x = new Map(); const y = { a: x };`},
		{Code: `const x = { a: 1 }; const y = x;`},
		{Code: `const x = { a: 1 }; let y = x.a; y += 1;`},
		{Code: `declare const xs: readonly { a: string }[]; const y = xs[0].a;`},
		{Code: `let x = { a: 1 }; const y = x.a; x = { a: 2 };`},
		{Code: `const x = { a: 1 }; const y = x.a; x.a = 2;`},
		{Code: `const x = { a: 1 }; const y = x.a; x.a++;`},
		{Code: `function run(x: { a: number }) { const y = x.a; x = { a: 2 }; return y; }`},
		{Code: `class Counter { #count = 0; next() { const previous = this.#count; this.#count += 1; return previous; } }`},
		{Code: useRedis + `const other = connection.client.duplicate();`, Options: options},
		{Code: useRedis + `connection.client.withAbortSignal(signal).get("a");`, Options: options},
		{Code: useRedis + `const value = connection.client.withAbortSignal(signal).get("a");`, Options: options},
		{Code: useRedis + `const client = connection.client.duplicate().withAbortSignal(signal);`, Options: options},
		{Code: useRedis + `const client = connection.client.withAbortSignal(signal);`},
		{Code: `declare const local: { withAbortSignal(): string }; const y = local.withAbortSignal();`, Options: options},
	}, []rule_tester.InvalidTestCase{
		{Code: `const x = { a: { b: 1 } }; const y = x.a; const z = y.b;`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "aliasVariable"}, {MessageId: "aliasVariable"}}},
		{Code: `class Reader { readonly #a = { b: 1 }; read() { const y = this.#a.b; return y; } }`, Errors: alias},
		{Code: `declare const x: { a?: { b: string } }; const y = x.a?.b;`, Errors: alias},
		{Code: `declare const x: { a?: { b: string } }; const y = (x.a!.b as string);`, Errors: alias},
		{Code: `function run({ x }: { x: { a: string } }) { const y: string = x.a; return y; }`, Errors: alias},
		{Code: `declare const xs: { a: string }[]; for (const x of xs) { const y = x.a; }`, Errors: alias},
		{Code: `const x = { a: 1 }; const y = x.a; const other = { a: 2 }; other.a = 3;`, Errors: alias},
		{Code: useRedis + `const client = connection.client.withAbortSignal(signal); client.get("a");`, Options: options, Errors: alias},
	})
}
