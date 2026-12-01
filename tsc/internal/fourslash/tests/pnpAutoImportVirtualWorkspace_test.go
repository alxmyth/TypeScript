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

// The app depends on virtual instances of @scope/lib, a workspace in packages/the-lib, and of
// peer-user, a cache package, made for the peer dependency it provides. The workspace is loaded
// from its own path and the cache package from its virtual path; auto-import offers the
// exports of both under the app's dependency names.
func TestPnpAutoImportVirtualWorkspace(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `
// @filename: /.pnp.cjs
module.exports = {};

// @filename: /.pnp.data.json
{
  "dependencyTreeRoots": [
    {"name": "project", "reference": "workspace:."},
    {"name": "app", "reference": "workspace:packages/app"},
    {"name": "@scope/lib", "reference": "workspace:packages/the-lib"},
    {"name": "@scope/peer", "reference": "workspace:packages/peer"}
  ],
  "ignorePatternData": null,
  "enableTopLevelFallback": false,
  "fallbackPool": [],
  "fallbackExclusionList": [],
  "packageRegistryData": [
    ["project", [
      ["workspace:.", {"packageLocation": "./", "packageDependencies": [["project", "workspace:."]], "linkType": "SOFT"}]
    ]],
    ["app", [
      ["workspace:packages/app", {
        "packageLocation": "./packages/app/",
        "packageDependencies": [
          ["@scope/lib", "virtual:2f1e#workspace:packages/the-lib"],
          ["@scope/peer", "workspace:packages/peer"],
          ["app", "workspace:packages/app"],
          ["peer-user", "virtual:2f1e#npm:1.0.0"]
        ],
        "linkType": "SOFT"
      }]
    ]],
    ["@scope/lib", [
      ["virtual:2f1e#workspace:packages/the-lib", {
        "packageLocation": "./.yarn/__virtual__/@scope-lib-virtual-2f1e/1/packages/the-lib/",
        "packageDependencies": [["@scope/lib", "virtual:2f1e#workspace:packages/the-lib"], ["@scope/peer", "workspace:packages/peer"]],
        "packagePeers": ["@scope/peer"],
        "linkType": "SOFT"
      }],
      ["workspace:packages/the-lib", {
        "packageLocation": "./packages/the-lib/",
        "packageDependencies": [["@scope/lib", "workspace:packages/the-lib"], ["@scope/peer", "workspace:packages/peer"]],
        "linkType": "SOFT"
      }]
    ]],
    ["@scope/peer", [
      ["workspace:packages/peer", {"packageLocation": "./packages/peer/", "packageDependencies": [["@scope/peer", "workspace:packages/peer"]], "linkType": "SOFT"}]
    ]],
    ["peer-user", [
      ["npm:1.0.0", {
        "packageLocation": "./.yarn/cache/peer-user-npm-1.0.0-0123456789/node_modules/peer-user/",
        "packageDependencies": [["peer-user", "npm:1.0.0"]],
        "linkType": "HARD"
      }],
      ["virtual:2f1e#npm:1.0.0", {
        "packageLocation": "./.yarn/__virtual__/peer-user-virtual-2f1e/0/cache/peer-user-npm-1.0.0-0123456789/node_modules/peer-user/",
        "packageDependencies": [["@scope/peer", "workspace:packages/peer"], ["peer-user", "virtual:2f1e#npm:1.0.0"]],
        "packagePeers": ["@scope/peer"],
        "linkType": "HARD"
      }]
    ]]
  ]
}

// @filename: /packages/peer/package.json
{ "name": "@scope/peer", "version": "1.0.0", "types": "./index.d.ts" }

// @filename: /packages/peer/index.d.ts
export interface PeerOptions { verbose: boolean }

// @filename: /packages/the-lib/package.json
{
  "name": "@scope/lib",
  "version": "1.0.0",
  "types": "./index.d.ts",
  "peerDependencies": { "@scope/peer": "*" },
  "devDependencies": { "@scope/peer": "workspace:*" }
}

// @filename: /packages/the-lib/index.d.ts
import type { PeerOptions } from "@scope/peer";
export declare class Store {
    options: PeerOptions;
}
export declare function makeStore(): Store;

// @filename: /.yarn/cache/peer-user-npm-1.0.0-0123456789/node_modules/peer-user/package.json
{ "name": "peer-user", "version": "1.0.0", "types": "./index.d.ts", "peerDependencies": { "@scope/peer": "*" } }

// @filename: /.yarn/cache/peer-user-npm-1.0.0-0123456789/node_modules/peer-user/index.d.ts
import type { PeerOptions } from "@scope/peer";
export declare function usePeer(options: PeerOptions): void;

// @filename: /packages/app/package.json
{
  "name": "app",
  "version": "1.0.0",
  "dependencies": { "@scope/lib": "workspace:*", "@scope/peer": "workspace:*", "peer-user": "1.0.0" }
}

// @filename: /packages/app/tsconfig.json
{ "compilerOptions": { "module": "preserve", "strict": true }, "include": ["src"] }

// @filename: /packages/app/src/uses.ts
import type { Store } from "@scope/lib";
import type { usePeer } from "peer-user";
export type Uses = [Store, typeof usePeer];

// @filename: /packages/app/src/index.ts
/**/
`
	f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	defer done()
	preferences := &lsutil.UserPreferences{
		IncludeCompletionsForModuleExports:    core.TSTrue,
		IncludeCompletionsForImportStatements: core.TSTrue,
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
				&lsproto.CompletionItem{
					Label: "makeStore",
					Data: &lsproto.CompletionItemData{
						AutoImport: &lsproto.AutoImportFix{
							ModuleSpecifier: "@scope/lib",
						},
					},
					Kind:                new(lsproto.CompletionItemKindFunction),
					AdditionalTextEdits: fourslash.AnyTextEdits,
					SortText:            new(string(ls.SortTextAutoImportSuggestions)),
				},
				&lsproto.CompletionItem{
					Label: "usePeer",
					Data: &lsproto.CompletionItemData{
						AutoImport: &lsproto.AutoImportFix{
							ModuleSpecifier: "peer-user",
						},
					},
					Kind:                new(lsproto.CompletionItemKindFunction),
					AdditionalTextEdits: fourslash.AnyTextEdits,
					SortText:            new(string(ls.SortTextAutoImportSuggestions)),
				},
			},
		},
	})

	// The program imports @scope/lib, so the project bucket and the app's PnP bucket both hold
	// its files; the PnP bucket must index them at the path the program loads them from.
	count := 0
	for _, item := range f.GetCompletions(t, preferences).Items {
		if item.Label == "makeStore" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("expected one makeStore completion, got %d", count)
	}
}
