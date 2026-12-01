currentDirectory::/home/src/workspaces/solution
useCaseSensitiveFileNames::true
Input::
//// [/home/src/workspaces/solution/.pnp.cjs] *new* 
module.exports = {};
//// [/home/src/workspaces/solution/.pnp.data.json] *new* 
{
    "dependencyTreeRoots": [
        {"name": "solution", "reference": "workspace:."},
        {"name": "app", "reference": "workspace:packages/app"},
        {"name": "@scope/lib", "reference": "workspace:packages/the-lib"},
        {"name": "@scope/peer", "reference": "workspace:packages/peer"}
    ],
    "ignorePatternData": null,
    "enableTopLevelFallback": false,
    "fallbackPool": [],
    "fallbackExclusionList": [],
    "packageRegistryData": [
        ["solution", [["workspace:.", {"packageLocation": "./", "packageDependencies": [["solution", "workspace:."]], "linkType": "SOFT"}]]],
        ["app", [["workspace:packages/app", {
            "packageLocation": "./packages/app/",
            "packageDependencies": [["@scope/lib", "virtual:2f1e#workspace:packages/the-lib"], ["@scope/peer", "workspace:packages/peer"], ["app", "workspace:packages/app"]],
            "linkType": "SOFT"
        }]]],
        ["@scope/lib", [
            ["virtual:2f1e#workspace:packages/the-lib", {
                "packageLocation": "./.yarn/__virtual__/@scope-lib-virtual-2f1e/1/packages/the-lib/",
                "packageDependencies": [["@scope/lib", "virtual:2f1e#workspace:packages/the-lib"], ["@scope/peer", "workspace:packages/peer"]],
                "packagePeers": ["@scope/peer"],
                "linkType": "SOFT"
            }],
            ["workspace:packages/the-lib", {
                "packageLocation": "./packages/the-lib/",
                "packageDependencies": [["@scope/lib", "workspace:packages/the-lib"], ["@scope/peer", "workspace:packages/peer"]],
                "linkType": "SOFT"
            }]
        ]],
        ["@scope/peer", [["workspace:packages/peer", {"packageLocation": "./packages/peer/", "packageDependencies": [["@scope/peer", "workspace:packages/peer"]], "linkType": "SOFT"}]]]
    ]
}
//// [/home/src/workspaces/solution/package.json] *new* 
{ "name": "solution", "private": true, "workspaces": ["packages/*"] }
//// [/home/src/workspaces/solution/packages/app/package.json] *new* 
{ "name": "app", "version": "1.0.0", "dependencies": { "@scope/lib": "workspace:*", "@scope/peer": "workspace:*" } }
//// [/home/src/workspaces/solution/packages/app/src/index.ts] *new* 
import { Store } from "@scope/lib";
export const store = new Store({ verbose: true });
//// [/home/src/workspaces/solution/packages/app/tsconfig.json] *new* 
{
    "compilerOptions": {
        "composite": true,
        "emitDeclarationOnly": true,
        "module": "esnext",
        "moduleResolution": "bundler",
        "strict": true,
        "rootDir": "./src",
        "outDir": "./dist"
    },
    "include": ["src"],
    "references": [{ "path": "../the-lib" }]
}
//// [/home/src/workspaces/solution/packages/peer/index.d.ts] *new* 
export interface PeerOptions { verbose: boolean }
//// [/home/src/workspaces/solution/packages/peer/package.json] *new* 
{ "name": "@scope/peer", "version": "1.0.0", "types": "./index.d.ts" }
//// [/home/src/workspaces/solution/packages/the-lib/package.json] *new* 
{
    "name": "@scope/lib",
    "version": "1.0.0",
    "main": "./src/index.ts",
    "peerDependencies": { "@scope/peer": "*" },
    "devDependencies": { "@scope/peer": "workspace:*" }
}
//// [/home/src/workspaces/solution/packages/the-lib/src/index.ts] *new* 
import type { PeerOptions } from "@scope/peer";
export class Store {
    private items: string[] = [];
    constructor(public options: PeerOptions) {}
}
//// [/home/src/workspaces/solution/packages/the-lib/tsconfig.json] *new* 
{
    "compilerOptions": {
        "composite": true,
        "emitDeclarationOnly": true,
        "module": "esnext",
        "moduleResolution": "bundler",
        "strict": true,
        "rootDir": "./src",
        "outDir": "./dist"
    },
    "include": ["src"]
}

tsc --b packages/app --verbose
ExitStatus:: Success
Output::
[[90mHH:MM:SS AM[0m] Projects in this build: 
    * packages/the-lib/tsconfig.json
    * packages/app/tsconfig.json

[[90mHH:MM:SS AM[0m] Project 'packages/the-lib/tsconfig.json' is out of date because output file 'packages/the-lib/tsconfig.tsbuildinfo' does not exist

[[90mHH:MM:SS AM[0m] Building project 'packages/the-lib/tsconfig.json'...

[[90mHH:MM:SS AM[0m] Project 'packages/app/tsconfig.json' is out of date because output file 'packages/app/tsconfig.tsbuildinfo' does not exist

[[90mHH:MM:SS AM[0m] Building project 'packages/app/tsconfig.json'...

//// [/home/src/tslibs/TS/Lib/lib.es2026.full.d.ts] *Lib*
/// <reference no-default-lib="true"/>
interface Boolean {}
interface Function {}
interface CallableFunction {}
interface NewableFunction {}
interface IArguments {}
interface Number { toExponential: any; }
interface Object {}
interface RegExp {}
interface String { charAt: any; }
interface Array<T> { length: number; [n: number]: T; }
interface ReadonlyArray<T> {}
interface SymbolConstructor {
    (desc?: string | number): symbol;
    for(name: string): symbol;
    readonly toStringTag: symbol;
}
declare var Symbol: SymbolConstructor;
interface Symbol {
    readonly [Symbol.toStringTag]: string;
}
declare const console: { log(msg: any): void; };
//// [/home/src/workspaces/solution/packages/app/dist/index.d.ts] *new* 
import { Store } from "@scope/lib";
export declare const store: Store;

//// [/home/src/workspaces/solution/packages/app/tsconfig.tsbuildinfo] *new* 
{"version":"FakeTSVersion","root":[4],"packageJsons":["./package.json","../peer/package.json","../the-lib/package.json"],"fileNames":["lib.es2026.full.d.ts","../peer/index.d.ts","../the-lib/dist/index.d.ts","./src/index.ts"],"fileInfos":[{"version":"8859c12c614ce56ba9a18e58384a198f-/// <reference no-default-lib=\"true\"/>\ninterface Boolean {}\ninterface Function {}\ninterface CallableFunction {}\ninterface NewableFunction {}\ninterface IArguments {}\ninterface Number { toExponential: any; }\ninterface Object {}\ninterface RegExp {}\ninterface String { charAt: any; }\ninterface Array<T> { length: number; [n: number]: T; }\ninterface ReadonlyArray<T> {}\ninterface SymbolConstructor {\n    (desc?: string | number): symbol;\n    for(name: string): symbol;\n    readonly toStringTag: symbol;\n}\ndeclare var Symbol: SymbolConstructor;\ninterface Symbol {\n    readonly [Symbol.toStringTag]: string;\n}\ndeclare const console: { log(msg: any): void; };","affectsGlobalScope":true,"impliedNodeFormat":1},"752bf90cfff65aab8f8e3100a42be749-export interface PeerOptions { verbose: boolean }","32985ad1a1876bad536852bc80e24b87-import type { PeerOptions } from \"@scope/peer\";\nexport declare class Store {\n    options: PeerOptions;\n    private items;\n    constructor(options: PeerOptions);\n}\n",{"version":"2133d0691bbb144e9ebc0c7ab8a8bf2b-import { Store } from \"@scope/lib\";\nexport const store = new Store({ verbose: true });","signature":"792a12572c249f2e9a8ed6f919f5e634-import { Store } from \"@scope/lib\";\nexport declare const store: Store;\n","impliedNodeFormat":1}],"fileIdsList":[[3],[2]],"options":{"composite":true,"emitDeclarationOnly":true,"module":99,"moduleResolution":100,"outDir":"./dist","rootDir":"./src","strict":true},"referencedMap":[[4,1],[3,2]],"latestChangedDtsFile":"./dist/index.d.ts"}
//// [/home/src/workspaces/solution/packages/app/tsconfig.tsbuildinfo.readable.baseline.txt] *new* 
{
  "version": "FakeTSVersion",
  "root": [
    {
      "files": [
        "./src/index.ts"
      ],
      "original": 4
    }
  ],
  "packageJsons": [
    "./package.json",
    "../peer/package.json",
    "../the-lib/package.json"
  ],
  "fileNames": [
    "lib.es2026.full.d.ts",
    "../peer/index.d.ts",
    "../the-lib/dist/index.d.ts",
    "./src/index.ts"
  ],
  "fileInfos": [
    {
      "fileName": "lib.es2026.full.d.ts",
      "version": "8859c12c614ce56ba9a18e58384a198f-/// <reference no-default-lib=\"true\"/>\ninterface Boolean {}\ninterface Function {}\ninterface CallableFunction {}\ninterface NewableFunction {}\ninterface IArguments {}\ninterface Number { toExponential: any; }\ninterface Object {}\ninterface RegExp {}\ninterface String { charAt: any; }\ninterface Array<T> { length: number; [n: number]: T; }\ninterface ReadonlyArray<T> {}\ninterface SymbolConstructor {\n    (desc?: string | number): symbol;\n    for(name: string): symbol;\n    readonly toStringTag: symbol;\n}\ndeclare var Symbol: SymbolConstructor;\ninterface Symbol {\n    readonly [Symbol.toStringTag]: string;\n}\ndeclare const console: { log(msg: any): void; };",
      "signature": "8859c12c614ce56ba9a18e58384a198f-/// <reference no-default-lib=\"true\"/>\ninterface Boolean {}\ninterface Function {}\ninterface CallableFunction {}\ninterface NewableFunction {}\ninterface IArguments {}\ninterface Number { toExponential: any; }\ninterface Object {}\ninterface RegExp {}\ninterface String { charAt: any; }\ninterface Array<T> { length: number; [n: number]: T; }\ninterface ReadonlyArray<T> {}\ninterface SymbolConstructor {\n    (desc?: string | number): symbol;\n    for(name: string): symbol;\n    readonly toStringTag: symbol;\n}\ndeclare var Symbol: SymbolConstructor;\ninterface Symbol {\n    readonly [Symbol.toStringTag]: string;\n}\ndeclare const console: { log(msg: any): void; };",
      "affectsGlobalScope": true,
      "impliedNodeFormat": "CommonJS",
      "original": {
        "version": "8859c12c614ce56ba9a18e58384a198f-/// <reference no-default-lib=\"true\"/>\ninterface Boolean {}\ninterface Function {}\ninterface CallableFunction {}\ninterface NewableFunction {}\ninterface IArguments {}\ninterface Number { toExponential: any; }\ninterface Object {}\ninterface RegExp {}\ninterface String { charAt: any; }\ninterface Array<T> { length: number; [n: number]: T; }\ninterface ReadonlyArray<T> {}\ninterface SymbolConstructor {\n    (desc?: string | number): symbol;\n    for(name: string): symbol;\n    readonly toStringTag: symbol;\n}\ndeclare var Symbol: SymbolConstructor;\ninterface Symbol {\n    readonly [Symbol.toStringTag]: string;\n}\ndeclare const console: { log(msg: any): void; };",
        "affectsGlobalScope": true,
        "impliedNodeFormat": 1
      }
    },
    {
      "fileName": "../peer/index.d.ts",
      "version": "752bf90cfff65aab8f8e3100a42be749-export interface PeerOptions { verbose: boolean }",
      "signature": "752bf90cfff65aab8f8e3100a42be749-export interface PeerOptions { verbose: boolean }",
      "impliedNodeFormat": "CommonJS"
    },
    {
      "fileName": "../the-lib/dist/index.d.ts",
      "version": "32985ad1a1876bad536852bc80e24b87-import type { PeerOptions } from \"@scope/peer\";\nexport declare class Store {\n    options: PeerOptions;\n    private items;\n    constructor(options: PeerOptions);\n}\n",
      "signature": "32985ad1a1876bad536852bc80e24b87-import type { PeerOptions } from \"@scope/peer\";\nexport declare class Store {\n    options: PeerOptions;\n    private items;\n    constructor(options: PeerOptions);\n}\n",
      "impliedNodeFormat": "CommonJS"
    },
    {
      "fileName": "./src/index.ts",
      "version": "2133d0691bbb144e9ebc0c7ab8a8bf2b-import { Store } from \"@scope/lib\";\nexport const store = new Store({ verbose: true });",
      "signature": "792a12572c249f2e9a8ed6f919f5e634-import { Store } from \"@scope/lib\";\nexport declare const store: Store;\n",
      "impliedNodeFormat": "CommonJS",
      "original": {
        "version": "2133d0691bbb144e9ebc0c7ab8a8bf2b-import { Store } from \"@scope/lib\";\nexport const store = new Store({ verbose: true });",
        "signature": "792a12572c249f2e9a8ed6f919f5e634-import { Store } from \"@scope/lib\";\nexport declare const store: Store;\n",
        "impliedNodeFormat": 1
      }
    }
  ],
  "fileIdsList": [
    [
      "../the-lib/dist/index.d.ts"
    ],
    [
      "../peer/index.d.ts"
    ]
  ],
  "options": {
    "composite": true,
    "emitDeclarationOnly": true,
    "module": 99,
    "moduleResolution": 100,
    "outDir": "./dist",
    "rootDir": "./src",
    "strict": true
  },
  "referencedMap": {
    "./src/index.ts": [
      "../the-lib/dist/index.d.ts"
    ],
    "../the-lib/dist/index.d.ts": [
      "../peer/index.d.ts"
    ]
  },
  "latestChangedDtsFile": "./dist/index.d.ts",
  "size": 1821
}
//// [/home/src/workspaces/solution/packages/the-lib/dist/index.d.ts] *new* 
import type { PeerOptions } from "@scope/peer";
export declare class Store {
    options: PeerOptions;
    private items;
    constructor(options: PeerOptions);
}

//// [/home/src/workspaces/solution/packages/the-lib/tsconfig.tsbuildinfo] *new* 
{"version":"FakeTSVersion","root":[3],"packageJsons":["../peer/package.json","./package.json"],"fileNames":["lib.es2026.full.d.ts","../peer/index.d.ts","./src/index.ts"],"fileInfos":[{"version":"8859c12c614ce56ba9a18e58384a198f-/// <reference no-default-lib=\"true\"/>\ninterface Boolean {}\ninterface Function {}\ninterface CallableFunction {}\ninterface NewableFunction {}\ninterface IArguments {}\ninterface Number { toExponential: any; }\ninterface Object {}\ninterface RegExp {}\ninterface String { charAt: any; }\ninterface Array<T> { length: number; [n: number]: T; }\ninterface ReadonlyArray<T> {}\ninterface SymbolConstructor {\n    (desc?: string | number): symbol;\n    for(name: string): symbol;\n    readonly toStringTag: symbol;\n}\ndeclare var Symbol: SymbolConstructor;\ninterface Symbol {\n    readonly [Symbol.toStringTag]: string;\n}\ndeclare const console: { log(msg: any): void; };","affectsGlobalScope":true,"impliedNodeFormat":1},"752bf90cfff65aab8f8e3100a42be749-export interface PeerOptions { verbose: boolean }",{"version":"cb9bee35bad58c1a79b77da122d6e7f4-import type { PeerOptions } from \"@scope/peer\";\nexport class Store {\n    private items: string[] = [];\n    constructor(public options: PeerOptions) {}\n}","signature":"32985ad1a1876bad536852bc80e24b87-import type { PeerOptions } from \"@scope/peer\";\nexport declare class Store {\n    options: PeerOptions;\n    private items;\n    constructor(options: PeerOptions);\n}\n","impliedNodeFormat":1}],"fileIdsList":[[2]],"options":{"composite":true,"emitDeclarationOnly":true,"module":99,"moduleResolution":100,"outDir":"./dist","rootDir":"./src","strict":true},"referencedMap":[[3,1]],"latestChangedDtsFile":"./dist/index.d.ts"}
//// [/home/src/workspaces/solution/packages/the-lib/tsconfig.tsbuildinfo.readable.baseline.txt] *new* 
{
  "version": "FakeTSVersion",
  "root": [
    {
      "files": [
        "./src/index.ts"
      ],
      "original": 3
    }
  ],
  "packageJsons": [
    "../peer/package.json",
    "./package.json"
  ],
  "fileNames": [
    "lib.es2026.full.d.ts",
    "../peer/index.d.ts",
    "./src/index.ts"
  ],
  "fileInfos": [
    {
      "fileName": "lib.es2026.full.d.ts",
      "version": "8859c12c614ce56ba9a18e58384a198f-/// <reference no-default-lib=\"true\"/>\ninterface Boolean {}\ninterface Function {}\ninterface CallableFunction {}\ninterface NewableFunction {}\ninterface IArguments {}\ninterface Number { toExponential: any; }\ninterface Object {}\ninterface RegExp {}\ninterface String { charAt: any; }\ninterface Array<T> { length: number; [n: number]: T; }\ninterface ReadonlyArray<T> {}\ninterface SymbolConstructor {\n    (desc?: string | number): symbol;\n    for(name: string): symbol;\n    readonly toStringTag: symbol;\n}\ndeclare var Symbol: SymbolConstructor;\ninterface Symbol {\n    readonly [Symbol.toStringTag]: string;\n}\ndeclare const console: { log(msg: any): void; };",
      "signature": "8859c12c614ce56ba9a18e58384a198f-/// <reference no-default-lib=\"true\"/>\ninterface Boolean {}\ninterface Function {}\ninterface CallableFunction {}\ninterface NewableFunction {}\ninterface IArguments {}\ninterface Number { toExponential: any; }\ninterface Object {}\ninterface RegExp {}\ninterface String { charAt: any; }\ninterface Array<T> { length: number; [n: number]: T; }\ninterface ReadonlyArray<T> {}\ninterface SymbolConstructor {\n    (desc?: string | number): symbol;\n    for(name: string): symbol;\n    readonly toStringTag: symbol;\n}\ndeclare var Symbol: SymbolConstructor;\ninterface Symbol {\n    readonly [Symbol.toStringTag]: string;\n}\ndeclare const console: { log(msg: any): void; };",
      "affectsGlobalScope": true,
      "impliedNodeFormat": "CommonJS",
      "original": {
        "version": "8859c12c614ce56ba9a18e58384a198f-/// <reference no-default-lib=\"true\"/>\ninterface Boolean {}\ninterface Function {}\ninterface CallableFunction {}\ninterface NewableFunction {}\ninterface IArguments {}\ninterface Number { toExponential: any; }\ninterface Object {}\ninterface RegExp {}\ninterface String { charAt: any; }\ninterface Array<T> { length: number; [n: number]: T; }\ninterface ReadonlyArray<T> {}\ninterface SymbolConstructor {\n    (desc?: string | number): symbol;\n    for(name: string): symbol;\n    readonly toStringTag: symbol;\n}\ndeclare var Symbol: SymbolConstructor;\ninterface Symbol {\n    readonly [Symbol.toStringTag]: string;\n}\ndeclare const console: { log(msg: any): void; };",
        "affectsGlobalScope": true,
        "impliedNodeFormat": 1
      }
    },
    {
      "fileName": "../peer/index.d.ts",
      "version": "752bf90cfff65aab8f8e3100a42be749-export interface PeerOptions { verbose: boolean }",
      "signature": "752bf90cfff65aab8f8e3100a42be749-export interface PeerOptions { verbose: boolean }",
      "impliedNodeFormat": "CommonJS"
    },
    {
      "fileName": "./src/index.ts",
      "version": "cb9bee35bad58c1a79b77da122d6e7f4-import type { PeerOptions } from \"@scope/peer\";\nexport class Store {\n    private items: string[] = [];\n    constructor(public options: PeerOptions) {}\n}",
      "signature": "32985ad1a1876bad536852bc80e24b87-import type { PeerOptions } from \"@scope/peer\";\nexport declare class Store {\n    options: PeerOptions;\n    private items;\n    constructor(options: PeerOptions);\n}\n",
      "impliedNodeFormat": "CommonJS",
      "original": {
        "version": "cb9bee35bad58c1a79b77da122d6e7f4-import type { PeerOptions } from \"@scope/peer\";\nexport class Store {\n    private items: string[] = [];\n    constructor(public options: PeerOptions) {}\n}",
        "signature": "32985ad1a1876bad536852bc80e24b87-import type { PeerOptions } from \"@scope/peer\";\nexport declare class Store {\n    options: PeerOptions;\n    private items;\n    constructor(options: PeerOptions);\n}\n",
        "impliedNodeFormat": 1
      }
    }
  ],
  "fileIdsList": [
    [
      "../peer/index.d.ts"
    ]
  ],
  "options": {
    "composite": true,
    "emitDeclarationOnly": true,
    "module": 99,
    "moduleResolution": 100,
    "outDir": "./dist",
    "rootDir": "./src",
    "strict": true
  },
  "referencedMap": {
    "./src/index.ts": [
      "../peer/index.d.ts"
    ]
  },
  "latestChangedDtsFile": "./dist/index.d.ts",
  "size": 1714
}

packages/the-lib/tsconfig.json::
SemanticDiagnostics::
*refresh*    /home/src/tslibs/TS/Lib/lib.es2026.full.d.ts
*refresh*    /home/src/workspaces/solution/packages/peer/index.d.ts
*refresh*    /home/src/workspaces/solution/packages/the-lib/src/index.ts
Signatures::
(stored at emit) /home/src/workspaces/solution/packages/the-lib/src/index.ts

packages/app/tsconfig.json::
SemanticDiagnostics::
*refresh*    /home/src/tslibs/TS/Lib/lib.es2026.full.d.ts
*refresh*    /home/src/workspaces/solution/packages/peer/index.d.ts
*refresh*    /home/src/workspaces/solution/packages/the-lib/dist/index.d.ts
*refresh*    /home/src/workspaces/solution/packages/app/src/index.ts
Signatures::
(stored at emit) /home/src/workspaces/solution/packages/app/src/index.ts


Edit [0]:: no change

tsc --b packages/app --verbose
ExitStatus:: Success
Output::
[[90mHH:MM:SS AM[0m] Projects in this build: 
    * packages/the-lib/tsconfig.json
    * packages/app/tsconfig.json

[[90mHH:MM:SS AM[0m] Project 'packages/the-lib/tsconfig.json' is up to date because newest input 'packages/the-lib/src/index.ts' is older than output 'packages/the-lib/tsconfig.tsbuildinfo'

[[90mHH:MM:SS AM[0m] Project 'packages/app/tsconfig.json' is up to date because newest input 'packages/app/src/index.ts' is older than output 'packages/app/tsconfig.tsbuildinfo'


