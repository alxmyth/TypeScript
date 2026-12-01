package tsctests

import (
	"strings"
	"testing"

	"github.com/microsoft/TypeScript/tsc/internal/execute"
	"github.com/microsoft/TypeScript/tsc/internal/fswatch"
	"gotest.tools/v3/assert"
)

const pnpProjectDir = "/home/src/workspaces/project"

// pnpManifestData returns the data of a Yarn PnP manifest, as Yarn writes it to .pnp.data.json with
// pnpEnableInlining: false. The project depends on the workspace c through a __virtual__ folder, as Yarn arranges for
// a workspace with peer dependencies, and on the package dep when withDep is set.
func pnpManifestData(withDep bool) string {
	dependencies := `["c", "virtual:0123#workspace:packages/c"]`
	if withDep {
		dependencies = `["dep", "npm:1.0.0"], ` + dependencies
	}
	return `{
  "dependencyTreeRoots": [{"name": "project", "reference": "workspace:."}],
  "ignorePatternData": null,
  "enableTopLevelFallback": false,
  "fallbackPool": [],
  "fallbackExclusionList": [],
  "packageRegistryData": [
    ["project", [["workspace:.", {"packageLocation": "./", "packageDependencies": [` + dependencies + `]}]]],
    ["dep", [["npm:1.0.0", {"packageLocation": "./.yarn/unplugged/dep-npm-1.0.0/node_modules/dep/", "packageDependencies": []}]]],
    ["c", [
      ["virtual:0123#workspace:packages/c", {"packageLocation": "./.yarn/__virtual__/c-virtual-0123/1/packages/c/", "packageDependencies": []}],
      ["workspace:packages/c", {"packageLocation": "./packages/c/", "packageDependencies": []}]
    ]]
  ]
}`
}

func pnpWatchFiles(tsconfig string, index string, withDep bool) FileMap {
	return FileMap{
		pnpProjectDir + "/.pnp.cjs":       "module.exports = {};",
		pnpProjectDir + "/.pnp.data.json": pnpManifestData(withDep),
		pnpProjectDir + "/package.json":   `{"name": "project"}`,
		pnpProjectDir + "/tsconfig.json":  tsconfig,
		pnpProjectDir + "/src/index.ts":   index,
		pnpProjectDir + "/.yarn/unplugged/dep-npm-1.0.0/node_modules/dep/package.json": `{"name": "dep", "types": "index.d.ts"}`,
		pnpProjectDir + "/.yarn/unplugged/dep-npm-1.0.0/node_modules/dep/index.d.ts":   `export declare const dep: number;`,
		pnpProjectDir + "/packages/c/package.json":                                     `{"name": "c", "types": "index.d.ts"}`,
		pnpProjectDir + "/packages/c/index.d.ts":                                       `export declare const c: number;`,
	}
}

// pnpWatchModes are tsc -w and tsc -b -w, with the tsconfig each needs.
var pnpWatchModes = []struct {
	name     string
	args     []string
	tsconfig string
}{
	{"watch", []string{"--watch"}, `{"compilerOptions": {"strict": true, "noEmit": true}, "include": ["src"]}`},
	{"build watch", []string{"--build", "--watch"}, `{"compilerOptions": {"strict": true, "composite": true, "outDir": "out"}, "include": ["src"]}`},
}

// TestWatchPnpRebuildsWhenVirtualPackageChanges verifies that editing a workspace that the program reaches through a
// __virtual__ folder rebuilds: the watch goes to the physical folder, and its events match the file of the program.
func TestWatchPnpRebuildsWhenVirtualPackageChanges(t *testing.T) {
	t.Parallel()
	for _, mode := range pnpWatchModes {
		t.Run(mode.name, func(t *testing.T) {
			t.Parallel()
			sys := newTestSys(&tscInput{
				files: pnpWatchFiles(mode.tsconfig, `import { c } from "c"; export const n: number = c;`, false),
				cwd:   pnpProjectDir,
			}, false)
			result := execute.CommandLine(t.Context(), sys, mode.args, sys)
			assert.Assert(t, result.Watcher != nil)
			output := sys.currentWrite.String()
			assert.Assert(t, strings.Contains(output, "Found 0 errors. Watching for file changes."), output)
			// A failed watch would also force the next cycle to rebuild everything, hiding a missed event.
			assert.Assert(t, !strings.Contains(output, "does not exist"), output)
			state := sys.mockWatchBackend.WatchState()
			assert.Assert(t, strings.Contains(state, "  "+pnpProjectDir+"/packages/c\n"), state)

			const physical = pnpProjectDir + "/packages/c/index.d.ts"
			sys.writeFileNoError(physical, `export declare const c: string;`)
			sys.mockWatchBackend.SendEvents([]fswatch.Event{{Kind: fswatch.EventUpdate, Path: physical}})
			sys.clearOutput()
			result.Watcher.DoCycle(t.Context())

			output = sys.currentWrite.String()
			assert.Assert(t, strings.Contains(output, "TS2322"), output)
			assert.Assert(t, strings.Contains(output, "Found 1 error. Watching for file changes."), output)

			// The package.json that the program read through the __virtual__ folder changes on disk too.
			sys.writeFileNoError(pnpProjectDir+"/packages/c/number.d.ts", `export declare const c: number;`)
			const packageJson = pnpProjectDir + "/packages/c/package.json"
			sys.writeFileNoError(packageJson, `{"name": "c", "types": "number.d.ts"}`)
			sys.mockWatchBackend.SendEvents([]fswatch.Event{{Kind: fswatch.EventUpdate, Path: packageJson}})
			sys.clearOutput()
			result.Watcher.DoCycle(t.Context())

			output = sys.currentWrite.String()
			assert.Assert(t, strings.Contains(output, "Found 0 errors. Watching for file changes."), output)
		})
	}
}
