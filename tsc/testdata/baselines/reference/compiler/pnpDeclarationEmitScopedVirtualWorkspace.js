//// [tests/cases/compiler/pnpDeclarationEmitScopedVirtualWorkspace.ts] ////

//// [.pnp.cjs]
module.exports = {};

//// [.pnp.data.json]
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

//// [package.json]
{ "name": "@scope/peer", "version": "1.0.0", "types": "./index.d.ts" }

//// [index.d.ts]
export interface PeerOptions { verbose: boolean }

//// [package.json]
{
  "name": "@scope/lib",
  "version": "1.0.0",
  "types": "./index.d.ts",
  "peerDependencies": { "@scope/peer": "*" },
  "devDependencies": { "@scope/peer": "workspace:*" }
}

//// [index.d.ts]
import type { PeerOptions } from "@scope/peer";
export declare class Store {
    private items;
    options: PeerOptions;
}

//// [widget.d.ts]
export interface Widget { name: string }

//// [package.json]
{
  "name": "mid",
  "version": "1.0.0",
  "types": "./index.d.ts",
  "dependencies": { "@scope/lib": "workspace:*", "@scope/peer": "workspace:*" }
}

//// [index.d.ts]
import type { Store } from "@scope/lib";
import type { Widget } from "@scope/lib/lib/widget";
export declare function makeStore(): Store;
export declare function makeWidget(): Widget;

//// [package.json]
{
  "name": "app",
  "version": "1.0.0",
  "dependencies": { "@scope/lib": "workspace:*", "@scope/peer": "workspace:*", "mid": "workspace:*" }
}

//// [index.ts]
import { makeStore, makeWidget } from "mid";

export const store = makeStore();
export const widget = makeWidget();


//// [index.js]
import { makeStore, makeWidget } from "mid";
export const store = makeStore();
export const widget = makeWidget();


//// [index.d.ts]
export declare const store: import("@scope/lib").Store;
export declare const widget: import("@scope/lib/lib/widget").Widget;
