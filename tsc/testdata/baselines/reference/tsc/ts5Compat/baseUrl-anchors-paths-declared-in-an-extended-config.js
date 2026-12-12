currentDirectory::/home/src/workspaces/project
useCaseSensitiveFileNames::true
Input::
//// [/home/src/workspaces/project/configs/base.json] *new* 
{"compilerOptions": {"target": "es2015", "baseUrl": "..", "paths": {"@lib/*": ["lib/*"]}}}
//// [/home/src/workspaces/project/index.ts] *new* 
import { fromLib } from "@lib/value"; export const value: number = fromLib;
//// [/home/src/workspaces/project/lib/value.ts] *new* 
export const fromLib = 1;
//// [/home/src/workspaces/project/tsconfig.json] *new* 
{"extends": "./configs/base.json"}

tsc --noEmit
ExitStatus:: Success
Output::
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

