// @noTypesAndSymbols: true
// @currentDirectory: /

// JavaScript that the PnP lookup finds is library code: with maxNodeModuleJsDepth 0 it is
// not loaded, and imports of it are untyped (TS7016), as for packages in node_modules and as
// in TypeScript 5.9 with Yarn. This holds for workspaces and their virtual instances, whose
// paths contain no node_modules folder. JavaScript reached through `paths` or a relative
// import is a program file and is loaded.

// @filename: /.pnp.cjs
module.exports = {};

// @filename: /.pnp.data.json
{
  "dependencyTreeRoots": [
    {"name": "project", "reference": "workspace:."},
    {"name": "app", "reference": "workspace:packages/app"},
    {"name": "jslib", "reference": "workspace:packages/jslib"},
    {"name": "peerlib", "reference": "workspace:packages/peerlib"}
  ],
  "ignorePatternData": null,
  "enableTopLevelFallback": false,
  "fallbackPool": [],
  "fallbackExclusionList": [],
  "packageRegistryData": [
    [null, [[null, {"packageLocation": "./", "packageDependencies": [["project", "workspace:."]], "linkType": "SOFT"}]]],
    ["project", [["workspace:.", {"packageLocation": "./", "packageDependencies": [["project", "workspace:."]], "linkType": "SOFT"}]]],
    ["app", [["workspace:packages/app", {
      "packageLocation": "./packages/app/",
      "packageDependencies": [
        ["app", "workspace:packages/app"],
        ["jslib", "workspace:packages/jslib"],
        ["peerlib", "virtual:0123456789abcdef#workspace:packages/peerlib"]
      ],
      "linkType": "SOFT"
    }]]],
    ["jslib", [["workspace:packages/jslib", {
      "packageLocation": "./packages/jslib/",
      "packageDependencies": [["jslib", "workspace:packages/jslib"]],
      "linkType": "SOFT"
    }]]],
    ["peerlib", [
      ["virtual:0123456789abcdef#workspace:packages/peerlib", {
        "packageLocation": "./.yarn/__virtual__/peerlib-virtual-0123456789/1/packages/peerlib/",
        "packageDependencies": [["peerlib", "virtual:0123456789abcdef#workspace:packages/peerlib"]],
        "packagePeers": [],
        "linkType": "SOFT"
      }],
      ["workspace:packages/peerlib", {
        "packageLocation": "./packages/peerlib/",
        "packageDependencies": [["peerlib", "workspace:packages/peerlib"]],
        "linkType": "SOFT"
      }]
    ]]
  ]
}

// @filename: /packages/app/tsconfig.json
{
  "compilerOptions": {
    "strict": true,
    "allowJs": true,
    "noEmit": true,
    "target": "es2022",
    "module": "esnext",
    "moduleResolution": "bundler",
    "paths": {
      "@jslib-paths/*": ["../jslib/*"]
    }
  },
  "files": ["src/index.ts"]
}

// @filename: /packages/app/package.json
{ "name": "app", "dependencies": { "jslib": "workspace:*", "peerlib": "workspace:*" } }

// @filename: /packages/jslib/package.json
{ "name": "jslib", "main": "./index.js" }

// @filename: /packages/jslib/index.js
export const present = 1;

// @filename: /packages/jslib/viaPaths.js
export const viaPaths = 1;

// @filename: /packages/jslib/viaRelative.js
export const viaRelative = 1;

// @filename: /packages/peerlib/package.json
{ "name": "peerlib", "main": "./index.js" }

// @filename: /packages/peerlib/index.js
export const present = 1;

// @filename: /packages/app/src/index.ts
import { missing } from "jslib";
import { missingToo } from "peerlib";
import { viaPaths } from "@jslib-paths/viaPaths";
import { viaRelative } from "../../jslib/viaRelative";

export const values = [missing, missingToo, viaPaths, viaRelative];
