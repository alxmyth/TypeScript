package fourslash_test

import (
	"testing"

	"github.com/microsoft/TypeScript/tsc/internal/fourslash"
	. "github.com/microsoft/TypeScript/tsc/internal/fourslash/tests/util"
	"github.com/microsoft/TypeScript/tsc/internal/testutil"
)

func TestPnpTypeRootsCompletions(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	// Explicit typeRoots replace the @types dependencies of the package in resolution, so
	// completions must not offer those dependencies either.
	const content = `
// @filename: /.pnp.cjs
// @noOpen: true
module.exports = {};

// @filename: /.pnp.data.json
// @noOpen: true
{
  "dependencyTreeRoots": [{"name": "project", "reference": "workspace:."}],
  "ignorePatternData": null,
  "enableTopLevelFallback": false,
  "fallbackPool": [],
  "fallbackExclusionList": [],
  "packageRegistryData": [
    ["project", [["workspace:.", {
      "packageLocation": "./",
      "packageDependencies": [["project", "workspace:."], ["@types/dep-c", "npm:1.0.0"]]
    }]]],
    ["@types/dep-c", [["npm:1.0.0", {
      "packageLocation": "./.yarn/cache/@types-dep-c-npm-1.0.0-t/node_modules/@types/dep-c/",
      "packageDependencies": [["@types/dep-c", "npm:1.0.0"]]
    }]]]
  ]
}

// @filename: /package.json
// @noOpen: true
{ "name": "project", "dependencies": { "@types/dep-c": "1.0.0" } }

// @filename: /tsconfig.json
// @noOpen: true
{ "compilerOptions": { "module": "esnext", "moduleResolution": "bundler", "typeRoots": ["./types"] }, "include": ["src"] }

// @filename: /types/local-lib/index.d.ts
// @noOpen: true
declare const localLib: number;

// @filename: /.yarn/cache/@types-dep-c-npm-1.0.0-t/node_modules/@types/dep-c/package.json
// @noOpen: true
{ "name": "@types/dep-c", "types": "./index.d.ts" }

// @filename: /.yarn/cache/@types-dep-c-npm-1.0.0-t/node_modules/@types/dep-c/index.d.ts
// @noOpen: true
export declare const c: number;

// @filename: /src/index.ts
/// <reference types="/*types*/" />
export {};
`
	f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	defer done()
	f.VerifyCompletions(t, "types", &fourslash.CompletionsExpectedList{
		IsIncomplete: false,
		ItemDefaults: &fourslash.CompletionsExpectedItemDefaults{
			CommitCharacters: &[]string{},
			EditRange:        Ignored,
		},
		Items: &fourslash.CompletionsExpectedItems{Unsorted: []fourslash.CompletionsExpectedItem{"local-lib"}},
	})
}
