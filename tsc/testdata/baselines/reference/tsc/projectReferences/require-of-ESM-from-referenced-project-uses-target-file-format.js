currentDirectory::/home/src/workspaces/project
useCaseSensitiveFileNames::true
Input::
//// [/home/src/workspaces/project/app/package.json] *new* 
{ "name": "app", "type": "commonjs" }
//// [/home/src/workspaces/project/app/src/index.ts] *new* 
import { a } from "../../lib/src/a.js"; // Error TS1479
//// [/home/src/workspaces/project/app/tsconfig.json] *new* 
{
    "compilerOptions": {
        "module": "node16",
        "rootDir": "src",
        "outDir": "dist"
    },
    "include": ["src"],
    "references": [
        { "path": "../lib" }
    ]
}
//// [/home/src/workspaces/project/lib/dist/a.d.ts] *new* 
export declare const a = 0;
//// [/home/src/workspaces/project/lib/package.json] *new* 
{ "name": "lib", "type": "module" }
//// [/home/src/workspaces/project/lib/src/a.ts] *new* 
export const a = 0;
//// [/home/src/workspaces/project/lib/tsconfig.json] *new* 
{
    "compilerOptions": {
        "composite": true,
        "module": "esnext",
        "moduleResolution": "bundler",
        "resolvePackageJsonExports": false,
        "resolvePackageJsonImports": false,
        "rootDir": "src",
        "outDir": "dist"
    },
    "include": ["src"]
}

tsc --p app --pretty false
ExitStatus:: DiagnosticsPresent_OutputsGenerated
Output::
app/src/index.ts(1,19): error TS1479: The current file is a CommonJS module whose imports will produce 'require' calls; however, the referenced file is an ECMAScript module and cannot be imported with 'require'. Consider writing a dynamic 'import("../../lib/src/a.js")' call instead.
  To convert this file to an ECMAScript module, change its file extension to '.mts' or create a local package.json file with `{ "type": "module" }`.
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
//// [/home/src/workspaces/project/app/dist/index.js] *new* 
"use strict";
Object.defineProperty(exports, "__esModule", { value: true });


