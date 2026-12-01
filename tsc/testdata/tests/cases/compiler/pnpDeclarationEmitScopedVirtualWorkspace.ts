// @strict: true
// @declaration: true
// @module: preserve

// The app reaches the types of @scope/lib, a workspace in packages/the-lib with a peer
// dependency, only through the declarations of another workspace. Declaration emit names them
// by the app's dependency on @scope/lib, scope and subpath included, whichever virtual
// instance or path they were loaded from, and never by the name of the package's directory.

// @filename: /.pnp.cjs
module.exports = {};

// @filename: /.pnp.data.json
{
  "dependencyTreeRoots": [
    {"name": "project", "reference": "workspace:."},
    {"name": "app", "reference": "workspace:packages/app"},
    {"name": "mid", "reference": "workspace:packages/middle"},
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
          ["@scope/lib", "virtual:bbbb#workspace:packages/the-lib"],
          ["@scope/peer", "workspace:packages/peer"],
          ["app", "workspace:packages/app"],
          ["mid", "workspace:packages/middle"]
        ],
        "linkType": "SOFT"
      }]
    ]],
    ["mid", [
      ["workspace:packages/middle", {
        "packageLocation": "./packages/middle/",
        "packageDependencies": [
          ["@scope/lib", "virtual:aaaa#workspace:packages/the-lib"],
          ["@scope/peer", "workspace:packages/peer"],
          ["mid", "workspace:packages/middle"]
        ],
        "linkType": "SOFT"
      }]
    ]],
    ["@scope/lib", [
      ["virtual:aaaa#workspace:packages/the-lib", {
        "packageLocation": "./.yarn/__virtual__/@scope-lib-virtual-aaaa/1/packages/the-lib/",
        "packageDependencies": [
          ["@scope/lib", "virtual:aaaa#workspace:packages/the-lib"],
          ["@scope/peer", "workspace:packages/peer"]
        ],
        "packagePeers": ["@scope/peer"],
        "linkType": "SOFT"
      }],
      ["virtual:bbbb#workspace:packages/the-lib", {
        "packageLocation": "./.yarn/__virtual__/@scope-lib-virtual-bbbb/1/packages/the-lib/",
        "packageDependencies": [
          ["@scope/lib", "virtual:bbbb#workspace:packages/the-lib"],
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
    ]]
  ]
}

// @filename: /tsconfig.json
{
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

// @filename: /packages/the-lib/lib/widget.d.ts
export interface Widget { name: string }

// @filename: /packages/middle/package.json
{
  "name": "mid",
  "version": "1.0.0",
  "types": "./index.d.ts",
  "dependencies": { "@scope/lib": "workspace:*", "@scope/peer": "workspace:*" }
}

// @filename: /packages/middle/index.d.ts
import type { Store } from "@scope/lib";
import type { Widget } from "@scope/lib/lib/widget";
export declare function makeStore(): Store;
export declare function makeWidget(): Widget;

// @filename: /packages/app/package.json
{
  "name": "app",
  "version": "1.0.0",
  "dependencies": { "@scope/lib": "workspace:*", "@scope/peer": "workspace:*", "mid": "workspace:*" }
}

// @filename: /packages/app/index.ts
import { makeStore, makeWidget } from "mid";

export const store = makeStore();
export const widget = makeWidget();
