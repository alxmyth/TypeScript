package fourslash_test

import (
	"fmt"
	"testing"

	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/fourslash"
	"github.com/microsoft/TypeScript/tsc/internal/testutil"
)

// The app reaches @scope/lib, a referenced workspace, through the virtual instance Yarn made for
// its peer dependency. Definitions are in the workspace's source, at its own path, whether or not
// the workspace's built output exists.
func TestPnpGoToDefinitionVirtualWorkspaceReference(t *testing.T) {
	t.Parallel()
	const builtOutput = `
// @filename: /packages/the-lib/dist/index.d.ts
import type { PeerOptions } from "@scope/peer";
export declare class Store {
    options?: PeerOptions | undefined;
    constructor(options?: PeerOptions);
}
`
	for _, layout := range []struct {
		name  string
		built bool
	}{
		{name: "", built: true},
		{name: "Unbuilt", built: false},
	} {
		t.Run("TestPnpGoToDefinitionVirtualWorkspaceReference"+layout.name, func(t *testing.T) {
			t.Parallel()
			defer testutil.RecoverAndFail(t, "Panic on fourslash test")
			content := fmt.Sprintf(`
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
        "packageDependencies": [["@scope/lib", "virtual:2f1e#workspace:packages/the-lib"], ["@scope/peer", "workspace:packages/peer"], ["app", "workspace:packages/app"]],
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
  "types": "./dist/index.d.ts",
  "peerDependencies": { "@scope/peer": "*" },
  "devDependencies": { "@scope/peer": "workspace:*" }
}

// @filename: /packages/the-lib/tsconfig.json
{ "compilerOptions": { "composite": true, "module": "preserve", "strict": true, "rootDir": "src", "outDir": "dist" }, "include": ["src"] }

// @filename: /packages/the-lib/src/index.ts
import type { PeerOptions } from "@scope/peer";
export class Store {
    constructor(public options?: PeerOptions) {}
}
%s
// @filename: /packages/app/package.json
{ "name": "app", "version": "1.0.0", "dependencies": { "@scope/lib": "workspace:*", "@scope/peer": "workspace:*" } }

// @filename: /packages/app/tsconfig.json
{
  "compilerOptions": { "composite": true, "module": "preserve", "strict": true, "rootDir": "src", "outDir": "dist" },
  "include": ["src"],
  "references": [{ "path": "../the-lib" }]
}

// @filename: /packages/app/src/index.ts
import { Store } from "@scope/lib";
export const store = new /*use*/Store();
`, core.IfElse(layout.built, builtOutput, ""))
			f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
			defer done()
			f.VerifyBaselineGoToDefinition(t, false /*includeOriginalSelectionRange*/, "use")
		})
	}
}
