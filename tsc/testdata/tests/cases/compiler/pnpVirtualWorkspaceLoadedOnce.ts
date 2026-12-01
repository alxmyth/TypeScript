// @strict: true
// @noEmit: true
// @module: preserve

// A workspace that declares peer dependencies is reached through a __virtual__ instance by name, and at
// its real path through `paths`. It is loaded once, from its real path, as a symlinked workspace is under the node_modules and pnpm linkers. A cache package with peer
// dependencies keeps its virtual path, through which its peer dependencies resolve.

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
      ["workspace:.", {
        "packageLocation": "./",
        "packageDependencies": [["project", "workspace:."]],
        "linkType": "SOFT"
      }]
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
        "packageDependencies": [
          ["@scope/lib", "virtual:2f1e#workspace:packages/the-lib"],
          ["@scope/peer", "workspace:packages/peer"]
        ],
        "packagePeers": ["@scope/peer"],
        "linkType": "SOFT"
      }],
      ["workspace:packages/the-lib", {
        "packageLocation": "./packages/the-lib/",
        "packageDependencies": [
          ["@scope/lib", "workspace:packages/the-lib"],
          ["@scope/peer", "workspace:packages/peer"]
        ],
        "linkType": "SOFT"
      }]
    ]],
    ["@scope/peer", [
      ["workspace:packages/peer", {
        "packageLocation": "./packages/peer/",
        "packageDependencies": [["@scope/peer", "workspace:packages/peer"]],
        "linkType": "SOFT"
      }]
    ]],
    ["peer-user", [
      ["npm:1.0.0", {
        "packageLocation": "./.yarn/cache/peer-user-npm-1.0.0-0123456789/node_modules/peer-user/",
        "packageDependencies": [["peer-user", "npm:1.0.0"]],
        "linkType": "HARD"
      }],
      ["virtual:2f1e#npm:1.0.0", {
        "packageLocation": "./.yarn/__virtual__/peer-user-virtual-2f1e/0/cache/peer-user-npm-1.0.0-0123456789/node_modules/peer-user/",
        "packageDependencies": [
          ["@scope/peer", "workspace:packages/peer"],
          ["peer-user", "virtual:2f1e#npm:1.0.0"]
        ],
        "packagePeers": ["@scope/peer"],
        "linkType": "HARD"
      }]
    ]]
  ]
}

// @filename: /tsconfig.json
{
  "compilerOptions": {
    "paths": {
      "lib-via-paths": ["./packages/the-lib/index.d.ts"]
    }
  },
  "files": ["packages/app/index.ts"]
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
    private items;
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

// @filename: /packages/app/index.ts
import { Store } from "@scope/lib";
import { makeStore } from "lib-via-paths";
import { usePeer } from "peer-user";

export const store: Store = makeStore();
usePeer(store.options);

export const byName = import("@scope/lib");
export const viaPaths = import("lib-via-paths");
export const cachePackage = import("peer-user");
