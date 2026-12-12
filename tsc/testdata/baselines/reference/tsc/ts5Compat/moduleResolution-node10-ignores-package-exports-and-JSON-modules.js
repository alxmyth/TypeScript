currentDirectory::/home/src/workspaces/project
useCaseSensitiveFileNames::true
Input::
//// [/home/src/workspaces/project/data.json] *new* 
{"a": 1}
//// [/home/src/workspaces/project/index.ts] *new* 
import { fromMain } from "pkg";
import data = require("./data.json");
export const value: number = fromMain;
export { data };
//// [/home/src/workspaces/project/node_modules/pkg/exports.d.ts] *new* 
export declare const fromExports: number;
//// [/home/src/workspaces/project/node_modules/pkg/main.d.ts] *new* 
export declare const fromMain: number;
//// [/home/src/workspaces/project/node_modules/pkg/package.json] *new* 
{
    "name": "pkg",
    "version": "1.0.0",
    "types": "main.d.ts",
    "exports": { ".": { "types": "./exports.d.ts" } }
}
//// [/home/src/workspaces/project/tsconfig.json] *new* 
{"compilerOptions": {"target": "es2015", "module": "commonjs", "moduleResolution": "node10"}}

tsc --noEmit
ExitStatus:: DiagnosticsPresent_OutputsGenerated
Output::
[96mindex.ts[0m:[93m2[0m:[93m23[0m - [91merror[0m[90m TS2732: [0mCannot find module './data.json'. Consider using '--resolveJsonModule' to import module with '.json' extension.

[7m2[0m import data = require("./data.json");
[7m [0m [91m                      ~~~~~~~~~~~~~[0m


Found 1 error in index.ts[90m:2[0m

//// [/home/src/tslibs/TS/Lib/lib.es6.d.ts] *Lib*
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

