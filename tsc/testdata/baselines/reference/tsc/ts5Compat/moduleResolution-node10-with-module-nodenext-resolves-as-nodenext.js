currentDirectory::/home/src/workspaces/project
useCaseSensitiveFileNames::true
Input::
//// [/home/src/workspaces/project/index.ts] *new* 
import { fromExports } from "pkg";
export const value: number = fromExports;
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
{"compilerOptions": {"target": "es2022", "module": "nodenext", "moduleResolution": "node10"}}

tsc --noEmit
ExitStatus:: Success
Output::
//// [/home/src/tslibs/TS/Lib/lib.es2022.full.d.ts] *Lib*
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

