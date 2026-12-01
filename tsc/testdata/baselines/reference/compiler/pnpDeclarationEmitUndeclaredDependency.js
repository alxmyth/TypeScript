//// [tests/cases/compiler/pnpDeclarationEmitUndeclaredDependency.ts] ////

//// [.pnp.cjs]
module.exports = {};

//// [.pnp.data.json]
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
          ["app", "workspace:packages/app"],
          ["inner", "npm:2.0.0"],
          ["wrapper", "npm:1.0.0"]
        ],
        "linkType": "SOFT"
      }]
    ]],
    ["wrapper", [
      ["npm:1.0.0", {
        "packageLocation": "./.yarn/cache/wrapper-npm-1.0.0-0123456789/node_modules/wrapper/",
        "packageDependencies": [
          ["deep", "npm:1.0.0"],
          ["inner", "npm:1.0.0"],
          ["wrapper", "npm:1.0.0"]
        ],
        "linkType": "HARD"
      }]
    ]],
    ["inner", [
      ["npm:1.0.0", {
        "packageLocation": "./.yarn/cache/inner-npm-1.0.0-0123456789/node_modules/inner/",
        "packageDependencies": [["inner", "npm:1.0.0"]],
        "linkType": "HARD"
      }],
      ["npm:2.0.0", {
        "packageLocation": "./.yarn/cache/inner-npm-2.0.0-0123456789/node_modules/inner/",
        "packageDependencies": [["inner", "npm:2.0.0"]],
        "linkType": "HARD"
      }]
    ]],
    ["deep", [
      ["npm:1.0.0", {
        "packageLocation": "./.yarn/cache/deep-npm-1.0.0-0123456789/node_modules/deep/",
        "packageDependencies": [["deep", "npm:1.0.0"]],
        "linkType": "HARD"
      }]
    ]]
  ]
}

//// [package.json]
{ "name": "wrapper", "version": "1.0.0", "types": "./index.d.ts" }

//// [index.d.ts]
import type { Inner } from "inner";
import type { Deep } from "deep";
export interface Wrapped { value: number }
export declare function wrap(): Wrapped;
export declare function makeInner(): Inner;
export declare function makeDeep(): Deep;

//// [package.json]
{ "name": "inner", "version": "1.0.0", "types": "./index.d.ts" }

//// [index.d.ts]
export interface Inner { version: 1 }

//// [package.json]
{ "name": "inner", "version": "2.0.0", "types": "./index.d.ts" }

//// [index.d.ts]
export interface Inner { version: 2 }

//// [package.json]
{ "name": "deep", "version": "1.0.0", "types": "./index.d.ts" }

//// [index.d.ts]
export interface Deep { deep: true }

//// [package.json]
{
  "name": "app",
  "version": "1.0.0",
  "dependencies": { "inner": "2.0.0", "wrapper": "1.0.0" }
}

//// [index.ts]
import { makeDeep, makeInner, wrap } from "wrapper";

export const declared = wrap();
export const otherVersion = makeInner();
export const undeclared = makeDeep();


//// [index.js]
import { makeDeep, makeInner, wrap } from "wrapper";
export const declared = wrap();
export const otherVersion = makeInner();
export const undeclared = makeDeep();
