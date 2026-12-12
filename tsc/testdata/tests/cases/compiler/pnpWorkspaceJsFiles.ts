// @strict: true

// JS in a dependency workspace is external only when found by package name:
// - by package name through a __virtual__ path: elided at maxNodeModuleJsDepth 0 (TS7016)
// - by relative import or a paths mapping: loaded and checked (TS2322 in each file)

// @filename: /.pnp.cjs
module.exports = {};

// @filename: /.pnp.data.json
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

// @filename: /package.json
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

// @filename: /tsconfig.json
{
  "compilerOptions": {
    "module": "esnext",
    "moduleResolution": "bundler",
    "allowJs": true,
    "checkJs": true,
    "maxNodeModuleJsDepth": 0,
    "rootDir": ".",
    "outDir": "./dist",
    "paths": {
      "@mapped/*": ["./packages/workspace-dep/*"]
    }
  },
  "include": ["src/**/*"]
}

// @filename: /packages/virtual-dep/package.json
{
  "name": "virtual-dep",
  "main": "./index.js"
}

// @filename: /packages/virtual-dep/index.js
export const virtualValue = 1;
/** @type {string} */
const virtualError = 0;

// @filename: /packages/workspace-dep/package.json
{
  "name": "workspace-dep"
}

// @filename: /packages/workspace-dep/relative.js
export const relativeValue = 1;
/** @type {string} */
const relativeError = 0;

// @filename: /packages/workspace-dep/mapped.js
export const mappedValue = 1;
/** @type {string} */
const mappedError = 0;

// @filename: /src/index.ts
import { virtualValue } from "virtual-dep";
import { relativeValue } from "../packages/workspace-dep/relative.js";
import { mappedValue } from "@mapped/mapped.js";

export const values = [virtualValue, relativeValue, mappedValue];
