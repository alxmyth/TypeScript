//// [tests/cases/compiler/pnpWorkspaceJsFiles.ts] ////

//// [.pnp.cjs]
module.exports = {};

//// [.pnp.data.json]
{
  "dependencyTreeRoots": [
    {
      "name": "project",
      "reference": "workspace:."
    }
  ],
  "ignorePatternData": null,
  "enableTopLevelFallback": false,
  "fallbackPool": [],
  "fallbackExclusionList": [],
  "packageRegistryData": [
    ["project", [
      ["workspace:.", {
        "packageLocation": "./",
        "packageDependencies": [
          ["virtual-dep", "virtual:0123456789abcdef#workspace:packages/virtual-dep"],
          ["workspace-dep", "workspace:packages/workspace-dep"]
        ]
      }]
    ]],
    ["virtual-dep", [
      ["virtual:0123456789abcdef#workspace:packages/virtual-dep", {
        "packageLocation": "./.yarn/__virtual__/virtual-dep-virtual-0123456789/1/packages/virtual-dep/",
        "packageDependencies": []
      }],
      ["workspace:packages/virtual-dep", {
        "packageLocation": "./packages/virtual-dep/",
        "packageDependencies": []
      }]
    ]],
    ["workspace-dep", [
      ["workspace:packages/workspace-dep", {
        "packageLocation": "./packages/workspace-dep/",
        "packageDependencies": []
      }]
    ]]
  ]
}

//// [package.json]
{
  "name": "project",
  "workspaces": [
    "packages/*"
  ],
  "dependencies": {
    "virtual-dep": "workspace:*",
    "workspace-dep": "workspace:*"
  }
}

//// [package.json]
{
  "name": "virtual-dep",
  "main": "./index.js"
}

//// [index.js]
export const virtualValue = 1;
/** @type {string} */
const virtualError = 0;

//// [package.json]
{
  "name": "workspace-dep"
}

//// [relative.js]
export const relativeValue = 1;
/** @type {string} */
const relativeError = 0;

//// [mapped.js]
export const mappedValue = 1;
/** @type {string} */
const mappedError = 0;

//// [index.ts]
import { virtualValue } from "virtual-dep";
import { relativeValue } from "../packages/workspace-dep/relative.js";
import { mappedValue } from "@mapped/mapped.js";

export const values = [virtualValue, relativeValue, mappedValue];


//// [relative.js]
export const relativeValue = 1;
/** @type {string} */
const relativeError = 0;
//// [mapped.js]
export const mappedValue = 1;
/** @type {string} */
const mappedError = 0;
//// [index.js]
import { virtualValue } from "virtual-dep";
import { relativeValue } from "../packages/workspace-dep/relative.js";
import { mappedValue } from "@mapped/mapped.js";
export const values = [virtualValue, relativeValue, mappedValue];
