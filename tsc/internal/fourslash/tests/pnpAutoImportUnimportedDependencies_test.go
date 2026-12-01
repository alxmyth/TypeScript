package fourslash_test

import (
	"testing"

	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/fourslash"
	. "github.com/microsoft/TypeScript/tsc/internal/fourslash/tests/util"
	"github.com/microsoft/TypeScript/tsc/internal/ls"
	"github.com/microsoft/TypeScript/tsc/internal/ls/lsutil"
	"github.com/microsoft/TypeScript/tsc/internal/lsp/lsproto"
	"github.com/microsoft/TypeScript/tsc/internal/testutil"
)

func TestPnpAutoImportUnimportedDependencies(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	// No package file is open or imported except imported-pkg, so only the PnP dependencies
	// of the app workspace can offer the other exports.
	const content = `
// @filename: /.pnp.cjs
// @noOpen: true
module.exports = {};

// @filename: /.pnp.data.json
// @noOpen: true
{
  "dependencyTreeRoots": [
    {"name": "project", "reference": "workspace:."},
    {"name": "app", "reference": "workspace:packages/app"},
    {"name": "lib", "reference": "workspace:packages/lib"}
  ],
  "ignorePatternData": null,
  "enableTopLevelFallback": false,
  "fallbackPool": [],
  "fallbackExclusionList": [],
  "packageRegistryData": [
    ["project", [["workspace:.", {
      "packageLocation": "./",
      "packageDependencies": [["project", "workspace:."], ["root-only", "npm:1.0.0"]]
    }]]],
    ["app", [["workspace:packages/app", {
      "packageLocation": "./packages/app/",
      "packageDependencies": [
        ["app", "workspace:packages/app"],
        ["dep-a", "npm:1.0.0"],
        ["@scope/dep-b", "npm:1.0.0"],
        ["dep-c", "npm:1.0.0"],
        ["@types/dep-c", "npm:1.0.0"],
        ["imported-pkg", "npm:1.0.0"],
        ["lib", "workspace:packages/lib"],
        ["dev-only", "npm:1.0.0"]
      ]
    }]]],
    ["lib", [["workspace:packages/lib", {
      "packageLocation": "./packages/lib/",
      "packageDependencies": [["lib", "workspace:packages/lib"]]
    }]]],
    ["dep-a", [["npm:1.0.0", {
      "packageLocation": "./.yarn/cache/dep-a-npm-1.0.0-a/node_modules/dep-a/",
      "packageDependencies": [["dep-a", "npm:1.0.0"]]
    }]]],
    ["@scope/dep-b", [["npm:1.0.0", {
      "packageLocation": "./.yarn/cache/@scope-dep-b-npm-1.0.0-b/node_modules/@scope/dep-b/",
      "packageDependencies": [["@scope/dep-b", "npm:1.0.0"]]
    }]]],
    ["dep-c", [["npm:1.0.0", {
      "packageLocation": "./.yarn/cache/dep-c-npm-1.0.0-c/node_modules/dep-c/",
      "packageDependencies": [["dep-c", "npm:1.0.0"]]
    }]]],
    ["@types/dep-c", [["npm:1.0.0", {
      "packageLocation": "./.yarn/cache/@types-dep-c-npm-1.0.0-t/node_modules/@types/dep-c/",
      "packageDependencies": [["@types/dep-c", "npm:1.0.0"]]
    }]]],
    ["imported-pkg", [["npm:1.0.0", {
      "packageLocation": "./.yarn/cache/imported-pkg-npm-1.0.0-i/node_modules/imported-pkg/",
      "packageDependencies": [["imported-pkg", "npm:1.0.0"]]
    }]]],
    ["dev-only", [["npm:1.0.0", {
      "packageLocation": "./.yarn/cache/dev-only-npm-1.0.0-d/node_modules/dev-only/",
      "packageDependencies": [["dev-only", "npm:1.0.0"]]
    }]]],
    ["root-only", [["npm:1.0.0", {
      "packageLocation": "./.yarn/cache/root-only-npm-1.0.0-r/node_modules/root-only/",
      "packageDependencies": [["root-only", "npm:1.0.0"]]
    }]]],
    ["stranger", [["npm:1.0.0", {
      "packageLocation": "./.yarn/cache/stranger-npm-1.0.0-s/node_modules/stranger/",
      "packageDependencies": [["stranger", "npm:1.0.0"]]
    }]]]
  ]
}

// @filename: /package.json
// @noOpen: true
{ "name": "project", "private": true, "workspaces": ["packages/*"], "dependencies": { "root-only": "1.0.0" } }

// @filename: /packages/app/package.json
// @noOpen: true
{
  "name": "app",
  "dependencies": {
    "dep-a": "1.0.0",
    "@scope/dep-b": "1.0.0",
    "dep-c": "1.0.0",
    "@types/dep-c": "1.0.0",
    "imported-pkg": "1.0.0",
    "lib": "workspace:^"
  },
  "devDependencies": { "dev-only": "1.0.0" }
}

// @filename: /packages/app/tsconfig.json
// @noOpen: true
{ "compilerOptions": { "module": "esnext", "moduleResolution": "bundler", "strict": true }, "include": ["src"] }

// @filename: /packages/lib/package.json
// @noOpen: true
{ "name": "lib", "types": "./index.d.ts" }

// @filename: /packages/lib/index.d.ts
// @noOpen: true
export declare function libFunction(): void;

// @filename: /.yarn/cache/dep-a-npm-1.0.0-a/node_modules/dep-a/package.json
// @noOpen: true
{ "name": "dep-a", "version": "1.0.0", "types": "./index.d.ts" }

// @filename: /.yarn/cache/dep-a-npm-1.0.0-a/node_modules/dep-a/index.d.ts
// @noOpen: true
export declare function depAFunction(): void;

// @filename: /.yarn/cache/@scope-dep-b-npm-1.0.0-b/node_modules/@scope/dep-b/package.json
// @noOpen: true
{ "name": "@scope/dep-b", "version": "1.0.0", "exports": { ".": { "types": "./index.d.ts" } } }

// @filename: /.yarn/cache/@scope-dep-b-npm-1.0.0-b/node_modules/@scope/dep-b/index.d.ts
// @noOpen: true
export declare const depBValue: number;

// @filename: /.yarn/cache/dep-c-npm-1.0.0-c/node_modules/dep-c/package.json
// @noOpen: true
{ "name": "dep-c", "version": "1.0.0", "main": "./index.js" }

// @filename: /.yarn/cache/dep-c-npm-1.0.0-c/node_modules/dep-c/index.js
// @noOpen: true
exports.depCValue = 1;

// @filename: /.yarn/cache/@types-dep-c-npm-1.0.0-t/node_modules/@types/dep-c/package.json
// @noOpen: true
{ "name": "@types/dep-c", "version": "1.0.0", "types": "./index.d.ts" }

// @filename: /.yarn/cache/@types-dep-c-npm-1.0.0-t/node_modules/@types/dep-c/index.d.ts
// @noOpen: true
export declare const depCValue: number;

// @filename: /.yarn/cache/imported-pkg-npm-1.0.0-i/node_modules/imported-pkg/package.json
// @noOpen: true
{ "name": "imported-pkg", "version": "1.0.0", "types": "./index.d.ts" }

// @filename: /.yarn/cache/imported-pkg-npm-1.0.0-i/node_modules/imported-pkg/index.d.ts
// @noOpen: true
export declare const importedValue: string;
export declare const importedOther: string;

// @filename: /.yarn/cache/dev-only-npm-1.0.0-d/node_modules/dev-only/package.json
// @noOpen: true
{ "name": "dev-only", "version": "1.0.0", "types": "./index.d.ts" }

// @filename: /.yarn/cache/dev-only-npm-1.0.0-d/node_modules/dev-only/index.d.ts
// @noOpen: true
export declare const devOnlyValue: number;

// @filename: /.yarn/cache/root-only-npm-1.0.0-r/node_modules/root-only/package.json
// @noOpen: true
{ "name": "root-only", "version": "1.0.0", "types": "./index.d.ts" }

// @filename: /.yarn/cache/root-only-npm-1.0.0-r/node_modules/root-only/index.d.ts
// @noOpen: true
export declare const rootOnlyValue: number;

// @filename: /.yarn/cache/stranger-npm-1.0.0-s/node_modules/stranger/package.json
// @noOpen: true
{ "name": "stranger", "version": "1.0.0", "types": "./index.d.ts" }

// @filename: /.yarn/cache/stranger-npm-1.0.0-s/node_modules/stranger/index.d.ts
// @noOpen: true
export declare const strangerValue: number;

// @filename: /packages/app/src/index.ts
import { importedValue } from "imported-pkg";
importedValue;
/**/
`
	f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	defer done()
	preferences := &lsutil.UserPreferences{
		IncludeCompletionsForModuleExports:    core.TSTrue,
		IncludeCompletionsForImportStatements: core.TSTrue,
	}
	autoImport := func(label string, moduleSpecifier string, kind lsproto.CompletionItemKind) *lsproto.CompletionItem {
		return &lsproto.CompletionItem{
			Label: label,
			Data: &lsproto.CompletionItemData{
				AutoImport: &lsproto.AutoImportFix{
					ModuleSpecifier: moduleSpecifier,
				},
			},
			Kind:                new(kind),
			AdditionalTextEdits: fourslash.AnyTextEdits,
			SortText:            new(string(ls.SortTextAutoImportSuggestions)),
		}
	}
	f.VerifyCompletions(t, "", &fourslash.CompletionsExpectedList{
		UserPreferences: preferences,
		IsIncomplete:    false,
		ItemDefaults: &fourslash.CompletionsExpectedItemDefaults{
			CommitCharacters: &DefaultCommitCharacters,
			EditRange:        Ignored,
		},
		Items: &fourslash.CompletionsExpectedItems{
			Includes: []fourslash.CompletionsExpectedItem{
				autoImport("depAFunction", "dep-a", lsproto.CompletionItemKindFunction),
				autoImport("depBValue", "@scope/dep-b", lsproto.CompletionItemKindVariable),
				// dep-c has no types of its own, so they come from the @types package it depends on.
				autoImport("depCValue", "dep-c", lsproto.CompletionItemKindVariable),
				autoImport("libFunction", "lib", lsproto.CompletionItemKindFunction),
				autoImport("importedOther", "imported-pkg", lsproto.CompletionItemKindVariable),
			},
			// Like node_modules buckets, PnP ones leave out devDependencies that nothing
			// imports. The dependencies of the root workspace and packages that are no
			// dependency of the app are not importable from it.
			Excludes: []string{"devOnlyValue", "rootOnlyValue", "strangerValue"},
		},
	})

	// imported-pkg is both in the program and a dependency; it must be offered once.
	count := 0
	for _, item := range f.GetCompletions(t, preferences).Items {
		if item.Label == "importedOther" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("expected one importedOther completion, got %d", count)
	}
}
