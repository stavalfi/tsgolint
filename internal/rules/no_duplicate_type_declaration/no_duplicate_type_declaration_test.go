package no_duplicate_type_declaration

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

var fileNames = []string{"dup-first.ts", "dup-second.ts"}

func others(fileName string, source string) map[string]string {
	files := map[string]string{}
	for _, other := range fileNames {
		if other != fileName {
			files[other] = source
		}
	}
	return files
}

func TestNoDuplicateTypeDeclaration(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoDuplicateTypeDeclarationRule, []rule_tester.ValidTestCase{
		{Code: `
export interface DupA { dupAlpha: string; dupBeta: number }
export interface DupB { dupAlpha: string; dupBeta: string }
    `},
		{Code: `
export interface DupC { dupGamma: string }
export interface DupD { dupGamma?: string }
    `},
		{Code: `
export interface DupE { dupDelta: string }
export interface DupF { readonly dupDelta: string }
    `},
		{Code: `
export interface DupEmptyA {}
export type DupEmptyB = {};
    `},
		{Code: `
export interface DupG { dupEps: string }
export type DupH = DupG;
    `},
		{Code: `
export interface DupBox<T> { dupValue: T }
export interface DupWrap<U> { dupValue: U }
    `},
		{Code: `
export interface DupMerged { dupZeta: string }
export interface DupMerged { dupEta: string }
    `},
		{
			FileName: "dup-second.ts",
			Files:    others("dup-second.ts", "export interface DupOther { dupTheta: number }"),
			Code:     "export type { DupOther } from \"./dup-first.ts\";\nexport interface DupMine { dupTheta: string }",
		},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
export interface DupUser { dupName: string; dupAge: number }
export type DupPerson = { dupAge: number; dupName: string };
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "duplicateType", Line: 3, Column: 13, EndLine: 3, EndColumn: 22},
			},
		},
		{
			Code: `
export interface DupKeyed { [key: string]: number }
export type DupKeyed2 = { [name: string]: number };
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "duplicateType", Line: 3, Column: 13, EndLine: 3, EndColumn: 22},
			},
		},
		{
			Code: `
export interface DupGen<T> { dupItem: T; dupCount: number }
export interface DupGen2<T> { dupCount: number; dupItem: T }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "duplicateType", Line: 3, Column: 18, EndLine: 3, EndColumn: 25},
			},
		},
		{
			Code: `
interface DupBase { dupIota: string }
export interface DupDerived extends DupBase {}
export type DupJoined = DupBase & { dupKappa: number };
export interface DupFlat { dupIota: string; dupKappa: number }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "duplicateType", Line: 3, Column: 18, EndLine: 3, EndColumn: 28},
				{MessageId: "duplicateType", Line: 5, Column: 18, EndLine: 5, EndColumn: 25},
			},
		},
		{
			FileName: "dup-second.ts",
			Files:    others("dup-second.ts", "export interface DupOther { dupLambda: string; dupMu: boolean }"),
			Code:     "export type { DupOther } from \"./dup-first.ts\";\nexport interface DupMine { dupMu: boolean; dupLambda: string }",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "duplicateType", Line: 2, Column: 18, EndLine: 2, EndColumn: 25},
			},
		},
	})
}
