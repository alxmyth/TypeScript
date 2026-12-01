// @noTypesAndSymbols: true
// @currentDirectory: /

// An explicit typeRoots replaces the default type roots, including the @types dependencies
// that PnP provides: "*" matches only the packages in ./typings, and "node", which is not in
// ./typings, is not found, because "types" entries skip the node_modules lookup when
// typeRoots is set.

// @filename: /.pnp.cjs
module.exports = {};

// @filename: /.pnp.data.json
{
  "dependencyTreeRoots": [{"name": "project", "reference": "workspace:."}],
  "ignorePatternData": null,
  "enableTopLevelFallback": false,
  "fallbackPool": [],
  "fallbackExclusionList": [],
  "packageRegistryData": [
    [null, [[null, {
      "packageLocation": "./",
      "packageDependencies": [["project", "workspace:."], ["@types/node", "npm:22.0.0"]],
      "linkType": "SOFT"
    }]]],
    ["project", [["workspace:.", {
      "packageLocation": "./",
      "packageDependencies": [["project", "workspace:."], ["@types/node", "npm:22.0.0"]],
      "linkType": "SOFT"
    }]]],
    ["@types/node", [["npm:22.0.0", {
      "packageLocation": "./.yarn/cache/@types-node-npm-22.0.0-0123456789-0123456789.zip/node_modules/@types/node/",
      "packageDependencies": [["@types/node", "npm:22.0.0"]],
      "linkType": "HARD"
    }]]]
  ]
}

// @filename: /tsconfig.json
{
  "compilerOptions": {
    "strict": true,
    "noEmit": true,
    "typeRoots": ["./typings"],
    "types": ["*", "node"]
  },
  "files": ["src/index.ts"]
}

// @filename: /package.json
{ "name": "project", "devDependencies": { "@types/node": "^22.0.0" } }

// @filename: /typings/local-global/index.d.ts
declare const LOCAL_GLOBAL: number;

// @filename: /.yarn/cache/@types-node-npm-22.0.0-0123456789-0123456789.zip/node_modules/@types/node/package.json
{ "name": "@types/node", "version": "22.0.0", "types": "index.d.ts" }

// @filename: /.yarn/cache/@types-node-npm-22.0.0-0123456789-0123456789.zip/node_modules/@types/node/index.d.ts
declare const NODE_GLOBAL: string;

// @filename: /src/index.ts
export const local: number = LOCAL_GLOBAL;
export const node: string = NODE_GLOBAL;
