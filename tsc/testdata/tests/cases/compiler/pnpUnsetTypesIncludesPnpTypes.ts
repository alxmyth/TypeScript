// @strict: true
// @noEmit: true

// An unset `types` includes every @types package the project depends on, as in TS 5.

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
          ["@types/pnp-globals", "npm:1.0.0"]
        ]
      }]
    ]],
    ["@types/pnp-globals", [
      ["npm:1.0.0", {
        "packageLocation": "./.yarn/cache/@types-pnp-globals-npm-1.0.0-abcd1234/node_modules/@types/pnp-globals/",
        "packageDependencies": []
      }]
    ]]
  ]
}

// @filename: /package.json
{
  "name": "project",
  "devDependencies": {
    "@types/pnp-globals": "1.0.0"
  }
}

// @filename: /tsconfig.json
{
  "exclude": [".pnp.cjs"],
  "compilerOptions": {
    "noEmit": true
  }
}

// @filename: /.yarn/cache/@types-pnp-globals-npm-1.0.0-abcd1234/node_modules/@types/pnp-globals/package.json
{
  "name": "@types/pnp-globals",
  "version": "1.0.0",
  "types": "index.d.ts"
}

// @filename: /.yarn/cache/@types-pnp-globals-npm-1.0.0-abcd1234/node_modules/@types/pnp-globals/index.d.ts
declare const fromPnpTypes: number;

// @filename: /index.ts
export const value: number = fromPnpTypes;
