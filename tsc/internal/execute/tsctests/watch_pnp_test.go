package tsctests

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/microsoft/TypeScript/tsc/internal/execute"
	"github.com/microsoft/TypeScript/tsc/internal/execute/tsc"
	"github.com/microsoft/TypeScript/tsc/internal/fswatch"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/vfs"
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

// pnpWatchCycle writes content to path, reports the change as the OS would, and returns what the next cycle prints.
func pnpWatchCycle(t *testing.T, sys *TestSys, watcher tsc.Watcher, path string, content string) string {
	t.Helper()
	sys.writeFileNoError(path, content)
	sys.mockWatchBackend.SendEvents([]fswatch.Event{{Kind: fswatch.EventUpdate, Path: path}})
	sys.clearOutput()
	watcher.DoCycle(t.Context())
	return sys.currentWrite.String()
}

// TestWatchPnpRebuildsWhenManifestChanges verifies that adding a dependency to the manifest and removing it again, as
// yarn install does, makes the error for the import appear and clear without a restart. Yarn rewrites only
// .pnp.data.json when pnpEnableInlining is false and the loader in .pnp.cjs is unchanged. The project is in a folder
// with its own package.json below the manifest, as a workspace is, so only the manifest's own watch covers the manifest.
func TestWatchPnpRebuildsWhenManifestChanges(t *testing.T) {
	t.Parallel()
	for _, mode := range pnpWatchModes {
		t.Run(mode.name, func(t *testing.T) {
			t.Parallel()
			files := pnpWatchFiles(mode.tsconfig, `import { dep } from "dep"; export const n: number = dep;`, false)
			for _, name := range []string{"/tsconfig.json", "/src/index.ts"} {
				files[pnpProjectDir+"/packages/app"+name] = files[pnpProjectDir+name]
				delete(files, pnpProjectDir+name)
			}
			files[pnpProjectDir+"/packages/app/package.json"] = `{"name": "app"}`
			const other = pnpProjectDir + "/packages/app/src/other.ts"
			files[other] = `export const o = 1;`
			sys := newTestSys(&tscInput{files: files, cwd: pnpProjectDir + "/packages/app"}, false)
			args := mode.args
			if mode.name == "build watch" {
				args = []string{"--build", "--watch", "--verbose"}
			}
			result := execute.CommandLine(t.Context(), sys, args, sys)
			assert.Assert(t, result.Watcher != nil)
			output := sys.currentWrite.String()
			assert.Assert(t, strings.Contains(output, "Found 1 error. Watching for file changes."), output)

			output = pnpWatchCycle(t, sys, result.Watcher, pnpProjectDir+"/.pnp.data.json", pnpManifestData(true))
			assert.Assert(t, strings.Contains(output, "Found 0 errors. Watching for file changes."), output)
			// With every import resolved, no failed lookup watches the manifest's folder either.
			state := sys.mockWatchBackend.WatchState()
			assert.Assert(t, strings.Contains(state, "  "+pnpProjectDir+"\n"), state)
			if mode.name == "build watch" {
				// The project built with the new manifest, so lost events that reset it find it up to date.
				sys.mockWatchBackend.SendOverflow()
				sys.clearOutput()
				result.Watcher.DoCycle(t.Context())
				output = sys.currentWrite.String()
				assert.Assert(t, strings.Contains(output, "is up to date"), output)
			}

			// A source edit in the same cycle must not let the program reuse the resolutions of the files it keeps.
			sys.writeFileNoError(other, `export const o = 2;`)
			sys.mockWatchBackend.SendEvents([]fswatch.Event{{Kind: fswatch.EventUpdate, Path: other}})
			output = pnpWatchCycle(t, sys, result.Watcher, pnpProjectDir+"/.pnp.data.json", pnpManifestData(false))
			assert.Assert(t, strings.Contains(output, "Found 1 error. Watching for file changes."), output)
		})
	}
}

// readHookFS runs the hook it was last given once, before the next read of path, for something that happens while a
// build runs.
type readHookFS struct {
	vfs.FS
	path string
	mu   sync.Mutex
	hook func()
}

func (f *readHookFS) setHook(hook func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.hook = hook
}

func (f *readHookFS) ReadFile(path tspath.RootedFilePath) (string, bool) {
	if path.AsString() == f.path {
		f.mu.Lock()
		hook := f.hook
		f.hook = nil
		f.mu.Unlock()
		if hook != nil {
			hook()
		}
	}
	return f.FS.ReadFile(path)
}

// TestWatchPnpReloadsManifestWrittenDuringFirstBuild verifies that a manifest that Yarn rewrites during the first build,
// before any watch exists to report it, loads as soon as that build ends.
func TestWatchPnpReloadsManifestWrittenDuringFirstBuild(t *testing.T) {
	t.Parallel()
	for _, mode := range pnpWatchModes {
		t.Run(mode.name, func(t *testing.T) {
			t.Parallel()
			sys := newTestSys(&tscInput{
				files: pnpWatchFiles(mode.tsconfig, `import { dep } from "dep"; export const n: number = dep;`, false),
				cwd:   pnpProjectDir,
			}, false)
			fs := &readHookFS{FS: sys.FS(), path: pnpProjectDir + "/src/index.ts", hook: func() {
				// The API reads its manifest on first use; make that read come before the install, as in a long build.
				assert.NilError(t, sys.PnpApi().ManifestError())
				sys.writeFileNoError(pnpProjectDir+"/.pnp.data.json", pnpManifestData(true))
			}}

			result := execute.CommandLine(t.Context(), &fsSystem{TestSys: sys, fs: fs}, mode.args, sys)

			assert.Assert(t, result.Watcher != nil)
			output := sys.currentWrite.String()
			firstBuild := strings.Index(output, "Found 1 error. Watching for file changes.")
			assert.Assert(t, firstBuild >= 0, output)
			assert.Assert(t, strings.Contains(output[firstBuild:], "Found 0 errors. Watching for file changes."), output)
		})
	}
}

// fsSystem is a test system that serves its files through fs.
type fsSystem struct {
	*TestSys
	fs vfs.FS
}

func (s *fsSystem) FS() vfs.FS {
	return s.fs
}

// TestBuildWatchPnpRebuildsProjectWhoseBuildWasCancelled verifies that a project still rebuilds with a new manifest when
// the cycle that loaded the manifest is cancelled during the project's build, even when lost events reset every project
// before the next cycle: the outputs alone would say that the project is up to date.
func TestBuildWatchPnpRebuildsProjectWhoseBuildWasCancelled(t *testing.T) {
	t.Parallel()
	sys := newTestSys(&tscInput{
		files: pnpWatchFiles(pnpWatchModes[1].tsconfig, `import { dep } from "dep"; export const n: number = dep;`, true),
		cwd:   pnpProjectDir,
	}, false)
	fs := &readHookFS{FS: sys.FS(), path: pnpProjectDir + "/src/index.ts"}
	result := execute.CommandLine(t.Context(), &fsSystem{TestSys: sys, fs: fs}, []string{"--build", "--watch"}, sys)
	assert.Assert(t, result.Watcher != nil)
	output := sys.currentWrite.String()
	assert.Assert(t, strings.Contains(output, "Found 0 errors. Watching for file changes."), output)

	sys.writeFileNoError(pnpProjectDir+"/.pnp.data.json", pnpManifestData(false))
	ctx, cancel := context.WithCancel(t.Context())
	fs.setHook(cancel)
	result.Watcher.DoCycle(ctx)
	assert.Assert(t, ctx.Err() != nil, "the build did not read the source file")

	sys.mockWatchBackend.SendOverflow()
	sys.clearOutput()
	result.Watcher.DoCycle(t.Context())
	output = sys.currentWrite.String()
	assert.Assert(t, strings.Contains(output, "TS2307"), output)
	assert.Assert(t, strings.Contains(output, "Found 1 error. Watching for file changes."), output)
}
