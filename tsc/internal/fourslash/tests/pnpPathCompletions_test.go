package fourslash_test

import (
	"testing"

	"github.com/microsoft/TypeScript/tsc/internal/fourslash"
	. "github.com/microsoft/TypeScript/tsc/internal/fourslash/tests/util"
	"github.com/microsoft/TypeScript/tsc/internal/lsp/lsproto"
	"github.com/microsoft/TypeScript/tsc/internal/testutil"
)

func TestPnpPathCompletions(t *testing.T) {
	t.Parallel()
	// Under PnP there is no node_modules directory: the packages a file can import are the
	// dependencies of its workspace, and their files are in the Yarn cache.
	const content = `
// @filename: /.pnp.cjs
// @noOpen: true
module.exports = {};

// @filename: /.pnp.data.json
// @noOpen: true
{
  "dependencyTreeRoots": [
    {"name": "project", "reference": "workspace:."},
    {"name": "app", "reference": "workspace:packages/app"}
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
        ["dep-b", "npm:1.0.0"],
        ["@scope/one", "npm:1.0.0"],
        ["@scope/two", "npm:1.0.0"],
        ["dep-c", "npm:1.0.0"],
        ["@types/dep-c", "npm:1.0.0"]
      ]
    }]]],
    ["dep-a", [["npm:1.0.0", {
      "packageLocation": "./.yarn/cache/dep-a-npm-1.0.0-a/node_modules/dep-a/",
      "packageDependencies": [["dep-a", "npm:1.0.0"]]
    }]]],
    ["dep-b", [["npm:1.0.0", {
      "packageLocation": "./.yarn/cache/dep-b-npm-1.0.0-b/node_modules/dep-b/",
      "packageDependencies": [["dep-b", "npm:1.0.0"]]
    }]]],
    ["@scope/one", [["npm:1.0.0", {
      "packageLocation": "./.yarn/cache/@scope-one-npm-1.0.0-o/node_modules/@scope/one/",
      "packageDependencies": [["@scope/one", "npm:1.0.0"]]
    }]]],
    ["@scope/two", [["npm:1.0.0", {
      "packageLocation": "./.yarn/cache/@scope-two-npm-1.0.0-w/node_modules/@scope/two/",
      "packageDependencies": [["@scope/two", "npm:1.0.0"]]
    }]]],
    ["dep-c", [["npm:1.0.0", {
      "packageLocation": "./.yarn/cache/dep-c-npm-1.0.0-c/node_modules/dep-c/",
      "packageDependencies": [["dep-c", "npm:1.0.0"]]
    }]]],
    ["@types/dep-c", [["npm:1.0.0", {
      "packageLocation": "./.yarn/cache/@types-dep-c-npm-1.0.0-t/node_modules/@types/dep-c/",
      "packageDependencies": [["@types/dep-c", "npm:1.0.0"]]
    }]]],
    ["root-only", [["npm:1.0.0", {
      "packageLocation": "./.yarn/cache/root-only-npm-1.0.0-r/node_modules/root-only/",
      "packageDependencies": [["root-only", "npm:1.0.0"]]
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
    "dep-b": "1.0.0",
    "@scope/one": "1.0.0",
    "@scope/two": "1.0.0",
    "dep-c": "1.0.0",
    "@types/dep-c": "1.0.0"
  }
}

// @filename: /packages/app/tsconfig.json
// @noOpen: true
{ "compilerOptions": { "module": "esnext", "moduleResolution": "bundler", "strict": true }, "include": ["src"] }

// @filename: /.yarn/cache/dep-a-npm-1.0.0-a/node_modules/dep-a/package.json
// @noOpen: true
{
  "name": "dep-a",
  "exports": {
    ".": { "types": "./index.d.ts" },
    "./feature": { "types": "./feature.d.ts" }
  }
}

// @filename: /.yarn/cache/dep-a-npm-1.0.0-a/node_modules/dep-a/index.d.ts
// @noOpen: true
export declare const a: number;

// @filename: /.yarn/cache/dep-a-npm-1.0.0-a/node_modules/dep-a/feature.d.ts
// @noOpen: true
export declare const feature: number;

// @filename: /.yarn/cache/dep-a-npm-1.0.0-a/node_modules/dep-a/internal.d.ts
// @noOpen: true
export declare const internal: number;

// @filename: /.yarn/cache/dep-b-npm-1.0.0-b/node_modules/dep-b/package.json
// @noOpen: true
{ "name": "dep-b", "types": "./index.d.ts" }

// @filename: /.yarn/cache/dep-b-npm-1.0.0-b/node_modules/dep-b/index.d.ts
// @noOpen: true
export declare const b: number;

// @filename: /.yarn/cache/dep-b-npm-1.0.0-b/node_modules/dep-b/utils.d.ts
// @noOpen: true
export declare const utils: number;

// @filename: /.yarn/cache/dep-b-npm-1.0.0-b/node_modules/dep-b/lib/helper.d.ts
// @noOpen: true
export declare const helper: number;

// @filename: /.yarn/cache/@scope-one-npm-1.0.0-o/node_modules/@scope/one/package.json
// @noOpen: true
{ "name": "@scope/one", "types": "./index.d.ts" }

// @filename: /.yarn/cache/@scope-one-npm-1.0.0-o/node_modules/@scope/one/index.d.ts
// @noOpen: true
export declare const one: number;

// @filename: /.yarn/cache/@scope-one-npm-1.0.0-o/node_modules/@scope/one/sub/inner.d.ts
// @noOpen: true
export declare const inner: number;

// @filename: /.yarn/cache/@scope-two-npm-1.0.0-w/node_modules/@scope/two/package.json
// @noOpen: true
{ "name": "@scope/two", "types": "./index.d.ts" }

// @filename: /.yarn/cache/@scope-two-npm-1.0.0-w/node_modules/@scope/two/index.d.ts
// @noOpen: true
export declare const two: number;

// @filename: /.yarn/cache/dep-c-npm-1.0.0-c/node_modules/dep-c/package.json
// @noOpen: true
{ "name": "dep-c", "main": "./index.js" }

// @filename: /.yarn/cache/dep-c-npm-1.0.0-c/node_modules/dep-c/index.js
// @noOpen: true
exports.c = 1;

// @filename: /.yarn/cache/@types-dep-c-npm-1.0.0-t/node_modules/@types/dep-c/package.json
// @noOpen: true
{ "name": "@types/dep-c", "types": "./index.d.ts" }

// @filename: /.yarn/cache/@types-dep-c-npm-1.0.0-t/node_modules/@types/dep-c/index.d.ts
// @noOpen: true
export declare const c: number;

// @filename: /.yarn/cache/@types-dep-c-npm-1.0.0-t/node_modules/@types/dep-c/extra.d.ts
// @noOpen: true
export declare const extra: number;

// @filename: /packages/app/src/index.ts
import {} from "/*packages*/";
import {} from "dep-a//*exports*/";
import {} from "dep-b//*directory*/";
import {} from "dep-b/lib/hel/*subdirectory*/";
import {} from "@scope//*scope*/";
import {} from "@scope/one/sub/in/*scopedSubdirectory*/";
import {} from "dep-c//*typings*/";
`
	file := func(label string, detail string) *lsproto.CompletionItem {
		return &lsproto.CompletionItem{Label: label, Kind: new(lsproto.CompletionItemKindFile), Detail: new(detail)}
	}
	folder := func(label string) *lsproto.CompletionItem {
		return &lsproto.CompletionItem{Label: label, Kind: new(lsproto.CompletionItemKindFolder), Detail: new(label)}
	}
	module := func(label string) *lsproto.CompletionItem {
		return &lsproto.CompletionItem{Label: label, Kind: new(lsproto.CompletionItemKindModule), Detail: new(label)}
	}
	tests := []struct {
		marker string
		items  *fourslash.CompletionsExpectedItems
	}{
		// The dependencies of the root workspace are not importable from the app.
		{"packages", &fourslash.CompletionsExpectedItems{Unsorted: []fourslash.CompletionsExpectedItem{
			module("dep-a"), module("dep-b"), module("@scope/one"), module("@scope/two"), module("dep-c"),
		}}},
		// The typed part of a path names a directory of the package, not its root.
		// The typed basename gives these items a text edit, so only their labels are compared.
		{"subdirectory", &fourslash.CompletionsExpectedItems{Unsorted: []fourslash.CompletionsExpectedItem{"helper"}}},
		{"scopedSubdirectory", &fourslash.CompletionsExpectedItems{Unsorted: []fourslash.CompletionsExpectedItem{"inner"}}},
		{"exports", &fourslash.CompletionsExpectedItems{Unsorted: []fourslash.CompletionsExpectedItem{
			file("feature", "feature.d.ts"),
		}}},
		{"directory", &fourslash.CompletionsExpectedItems{
			Includes: []fourslash.CompletionsExpectedItem{file("index", "index.d.ts"), file("utils", "utils.d.ts"), folder("lib")},
		}},
		{"scope", &fourslash.CompletionsExpectedItems{Unsorted: []fourslash.CompletionsExpectedItem{
			folder("one"), folder("two"),
		}}},
		// dep-c has no types of its own; its @types package provides them.
		{"typings", &fourslash.CompletionsExpectedItems{
			Includes: []fourslash.CompletionsExpectedItem{file("index", "index.d.ts"), file("extra", "extra.d.ts")},
		}},
	}
	for _, test := range tests {
		t.Run(test.marker, func(t *testing.T) {
			t.Parallel()
			defer testutil.RecoverAndFail(t, "Panic on fourslash test")
			f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
			defer done()
			f.VerifyCompletions(t, test.marker, &fourslash.CompletionsExpectedList{
				IsIncomplete: false,
				ItemDefaults: &fourslash.CompletionsExpectedItemDefaults{
					CommitCharacters: &[]string{},
					EditRange:        Ignored,
				},
				Items: test.items,
			})
		})
	}
}
