package require_redis_abort_signal

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

const redisDeclaration = `
declare class RedisClient {
  withAbortSignal(signal: AbortSignal): RedisClientType;
  withTypeMapping(mapping: object): RedisClientType;
  asap(): RedisClientType;
  duplicate(): RedisClientType;
  on(event: string, listener: () => void): this;
  connect(): Promise<RedisClientType>;
  destroy(): void;
  scanIterator(): AsyncGenerator<string[]>;
}
type RedisClientType = RedisClient & {
  get(key: string): Promise<string | null>;
  set(key: string, value: string): Promise<string>;
};
declare const client: RedisClientType;
declare const connection: { readonly client: RedisClientType };
declare const signal: AbortSignal;
declare const cache: { get(key: string): string };
`

func TestRequireRedisAbortSignal(t *testing.T) {
	t.Parallel()
	errors := func(count int) []rule_tester.InvalidTestCaseError {
		found := make([]rule_tester.InvalidTestCaseError, count)
		for i := range found {
			found[i] = rule_tester.InvalidTestCaseError{MessageId: "missingAbortSignal"}
		}
		return found
	}
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &RequireRedisAbortSignalRule, []rule_tester.ValidTestCase{
		{Code: redisDeclaration + `client.withAbortSignal(signal).get("a");`},
		{Code: redisDeclaration + `connection.client.withAbortSignal(signal).get("a");`},
		{Code: redisDeclaration + `connection.client.withAbortSignal(signal).withTypeMapping({}).get("a");`},
		{Code: redisDeclaration + `connection.client.withTypeMapping({}).withAbortSignal(signal).get("a");`},
		{Code: redisDeclaration + `(client.withAbortSignal(signal) as RedisClientType)!.get("a");`},
		{Code: redisDeclaration + `const bound = connection.client.withAbortSignal(signal); bound.get("a"); bound.set("a", "b");`},
		{Code: redisDeclaration + `const bound = client.withAbortSignal(signal); const fast = bound.asap(); fast.get("a");`},
		{Code: redisDeclaration + `const bound = client.withAbortSignal(signal); for await (const keys of bound.scanIterator()) { void keys; }`},
		{Code: redisDeclaration + `client.on("error", () => {}); client.connect(); client.destroy(); client.duplicate();`},
		{Code: redisDeclaration + `cache.get("a");`},
		{Code: redisDeclaration + `function read(value: any) { value.get("a"); }`},
	}, []rule_tester.InvalidTestCase{
		{Code: redisDeclaration + `client.get("a");`, Errors: errors(1)},
		{Code: redisDeclaration + `connection.client.get("a");`, Errors: errors(1)},
		{Code: redisDeclaration + `connection.client.scanIterator();`, Errors: errors(1)},
		{Code: redisDeclaration + `client.withTypeMapping({}).get("a");`, Errors: errors(1)},
		{Code: redisDeclaration + `const plain = connection.client; plain.get("a"); plain.set("a", "b");`, Errors: errors(2)},
		{Code: redisDeclaration + `let bound = client.withAbortSignal(signal); bound = client; bound.get("a");`, Errors: errors(1)},
		{Code: redisDeclaration + `client.duplicate().get("a");`, Errors: errors(1)},
		{Code: redisDeclaration + `client.withAbortSignal(signal).duplicate().get("a");`, Errors: errors(1)},
		{Code: redisDeclaration + `client["get"]("a");`, Errors: errors(1)},
		{Code: redisDeclaration + `declare const maybe: RedisClientType | undefined; maybe?.get("a");`, Errors: errors(1)},
		{Code: redisDeclaration + `function read<T extends RedisClientType>(redis: T) { return redis.get("a"); }`, Errors: errors(1)},
		{Code: redisDeclaration + `class Store { readonly #client: RedisClientType = client; read() { return this.#client.get("a"); } }`, Errors: errors(1)},
	})
}
