package no_tagged_template

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoTaggedTemplate(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoTaggedTemplateRule, []rule_tester.ValidTestCase{
		{Code: "declare const n: number; const value = `a${n}b`;"},
		{Code: "declare function tag(parts: TemplateStringsArray): string; const value = tag(Object.assign([\"a\"], { raw: [\"a\"] }));"},
		// no-string-raw reports and rewrites String.raw.
		{Code: "const pattern = String.raw`\\d+`;"},
	}, []rule_tester.InvalidTestCase{
		{
			Code:   "declare function tag(parts: TemplateStringsArray): string; const value = tag`a`;",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "taggedTemplate", Line: 1, Column: 74, EndColumn: 80}},
		},
		{
			Code:   "declare const sql: { (parts: TemplateStringsArray, ...values: unknown[]): string }; declare const n: number; const query = sql`select ${n}`;",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "taggedTemplate"}},
		},
		{
			Code:   "declare const db: { sql(parts: TemplateStringsArray): string }; const query = db.sql`select 1`;",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "taggedTemplate"}},
		},
	})
}
