// @noTypesAndSymbols: true
// @currentDirectory: /

// A configured node_modules/<scope> type root, which PnP does not create, stands for the
// <scope> dependencies of the project, as node_modules/<scope> holds them with the
// node_modules linkers: "node" is found through ./node_modules/@types, and "zip-globals"
// through ./node_modules/@vendor.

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
      "packageDependencies": [["project", "workspace:."], ["@types/node", "npm:22.0.0"], ["@vendor/zip-globals", "npm:1.0.0"]],
      "linkType": "SOFT"
    }]]],
    ["project", [["workspace:.", {
      "packageLocation": "./",
      "packageDependencies": [["project", "workspace:."], ["@types/node", "npm:22.0.0"], ["@vendor/zip-globals", "npm:1.0.0"]],
      "linkType": "SOFT"
    }]]],
    ["@types/node", [["npm:22.0.0", {
      "packageLocation": "./.yarn/cache/@types-node-npm-22.0.0-0123456789-0123456789.zip/node_modules/@types/node/",
      "packageDependencies": [["@types/node", "npm:22.0.0"]],
      "linkType": "HARD"
    }]]],
    ["@vendor/zip-globals", [["npm:1.0.0", {
      "packageLocation": "./.yarn/cache/@vendor-zip-globals-npm-1.0.0-0123456789-0123456789.zip/node_modules/@vendor/zip-globals/",
      "packageDependencies": [["@vendor/zip-globals", "npm:1.0.0"]],
      "linkType": "HARD"
    }]]]
  ]
}

// @filename: /tsconfig.json
{
  "compilerOptions": {
    "strict": true,
    "noEmit": true,
    "typeRoots": ["./node_modules/@types", "./node_modules/@vendor"],
    "types": ["node", "zip-globals"]
  },
  "files": ["src/index.ts"]
}

// @filename: /package.json
{ "name": "project", "devDependencies": { "@types/node": "^22.0.0", "@vendor/zip-globals": "^1.0.0" } }

// @filename: /.yarn/cache/@types-node-npm-22.0.0-0123456789-0123456789.zip/node_modules/@types/node/package.json
{ "name": "@types/node", "version": "22.0.0", "types": "index.d.ts" }

// @filename: /.yarn/cache/@types-node-npm-22.0.0-0123456789-0123456789.zip/node_modules/@types/node/index.d.ts
declare const NODE_GLOBAL: string;

// @filename: /.yarn/cache/@vendor-zip-globals-npm-1.0.0-0123456789-0123456789.zip/node_modules/@vendor/zip-globals/package.json
{ "name": "@vendor/zip-globals", "version": "1.0.0", "types": "index.d.ts" }

// @filename: /.yarn/cache/@vendor-zip-globals-npm-1.0.0-0123456789-0123456789.zip/node_modules/@vendor/zip-globals/index.d.ts
declare const ZIP_GLOBAL: "zip-global";

// @filename: /src/index.ts
export const node: string = NODE_GLOBAL;
export const zip: "zip-global" = ZIP_GLOBAL;
