package project_test

import (
	"context"
	"strings"
	"testing"

	"github.com/microsoft/TypeScript/tsc/internal/bundled"
	"github.com/microsoft/TypeScript/tsc/internal/glob"
	"github.com/microsoft/TypeScript/tsc/internal/lsp/lsproto"
	"github.com/microsoft/TypeScript/tsc/internal/pnp"
	"github.com/microsoft/TypeScript/tsc/internal/project"
	"github.com/microsoft/TypeScript/tsc/internal/testutil/projecttestutil"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"gotest.tools/v3/assert"
)

const pnpIndexURI = lsproto.DocumentUri("file:///repo/src/index.ts")

// pnpSplitLoader is a .pnp.cjs that leaves its data to .pnp.data.json.
const pnpSplitLoader = "module.exports = {};\n"

// pnpManifestData returns the data of a Yarn PnP manifest whose workspace, in the folder of
// the manifest, depends on each of deps, which the install put in packages/<dep>/.
func pnpManifestData(deps ...string) string {
	dependencies := make([]string, 0, len(deps))
	registry := make([]string, 0, len(deps)+1)
	for _, dep := range deps {
		dependencies = append(dependencies, `["`+dep+`", "npm:1.0.0"]`)
		registry = append(registry, `["`+dep+`", [["npm:1.0.0", {"packageLocation": "./packages/`+dep+`/", "packageDependencies": []}]]]`)
	}
	registry = append(registry, `["repo", [["workspace:.", {"packageLocation": "./", "packageDependencies": [`+strings.Join(dependencies, ", ")+`]}]]]`)
	return `{
  "dependencyTreeRoots": [{"name": "repo", "reference": "workspace:."}],
  "enableTopLevelFallback": false,
  "fallbackPool": [],
  "fallbackExclusionList": [],
  "packageRegistryData": [` + strings.Join(registry, ", ") + `]
}`
}

// pnpRepoFiles returns a repository at /repo whose index.ts imports the packages a and b,
// which only a PnP manifest makes available, with the manifest data of an install of deps.
func pnpRepoFiles(deps ...string) map[string]any {
	return map[string]any{
		"/repo/.pnp.cjs":                pnpSplitLoader,
		"/repo/.pnp.data.json":          pnpManifestData(deps...),
		"/repo/package.json":            `{"name": "repo"}`,
		"/repo/tsconfig.json":           `{"compilerOptions": {"noLib": true, "module": "nodenext"}, "include": ["src"]}`,
		"/repo/src/index.ts":            "import { a } from \"a\";\nimport { b } from \"b\";\nexport const value = a + b;\n",
		"/repo/packages/a/package.json": `{"name": "a", "version": "1.0.0", "types": "./index.d.ts"}`,
		"/repo/packages/a/index.d.ts":   "export declare const a: number;\n",
		"/repo/packages/b/package.json": `{"name": "b", "version": "1.0.0", "types": "./index.d.ts"}`,
		"/repo/packages/b/index.d.ts":   "export declare const b: number;\n",
	}
}

// setupPnpSession starts a session in cwd with the PnP API that the language server finds
// from there.
func setupPnpSession(t *testing.T, files map[string]any, cwd tspath.RootedDirectoryPath) (*project.Session, *projecttestutil.SessionUtils) {
	t.Helper()
	options := project.SessionOptions{
		CurrentDirectory:   cwd,
		DefaultLibraryPath: bundled.LibPath(),
		TypingsLocation:    projecttestutil.TestTypingsDirectory,
		PositionEncoding:   lsproto.PositionEncodingKindUTF8,
		WatchEnabled:       true,
		LoggingEnabled:     true,
	}
	init, utils := projecttestutil.GetSessionInitOptions(files, &options, nil)
	init.PnpApi = pnp.InitPnpApi(init.FS, cwd.AsString())
	assert.Assert(t, init.PnpApi != nil)
	session := project.NewSession(init)
	t.Cleanup(session.Close)
	return session, utils
}

// programHasFile reports whether the program of the project of uri includes fileName.
func programHasFile(t *testing.T, session *project.Session, uri lsproto.DocumentUri, fileName tspath.RootedFilePath) bool {
	t.Helper()
	ls, err := session.GetLanguageService(context.Background(), uri)
	assert.NilError(t, err)
	return ls.GetProgram().GetSourceFile(fileName) != nil
}

func TestPnpDataFileChangeRefreshesTheApi(t *testing.T) {
	t.Parallel()
	files := pnpRepoFiles("a")
	session, utils := setupPnpSession(t, files, "/repo")
	ctx := context.Background()
	session.DidOpenFile(ctx, pnpIndexURI, 1, files["/repo/src/index.ts"].(string), lsproto.LanguageKindTypeScript)
	assert.Assert(t, programHasFile(t, session, pnpIndexURI, "/repo/packages/a/index.d.ts"))
	assert.Assert(t, !programHasFile(t, session, pnpIndexURI, "/repo/packages/b/index.d.ts"))

	// An install that adds a package rewrites only the data of a loader that does not
	// inline it.
	assert.NilError(t, utils.FS().WriteFile("/repo/.pnp.data.json", pnpManifestData("a", "b")))
	session.DidChangeWatchedFiles(ctx, []*lsproto.FileEvent{
		{Type: lsproto.FileChangeTypeChanged, Uri: "file:///repo/.pnp.data.json"},
	})

	assert.Assert(t, programHasFile(t, session, pnpIndexURI, "/repo/packages/b/index.d.ts"))

	// Yarn replaces the file by renaming a new one over it, which a client may report as created.
	assert.NilError(t, utils.FS().WriteFile("/repo/.pnp.data.json", pnpManifestData("a")))
	session.DidChangeWatchedFiles(ctx, []*lsproto.FileEvent{
		{Type: lsproto.FileChangeTypeCreated, Uri: "file:///repo/.pnp.data.json"},
	})

	assert.Assert(t, !programHasFile(t, session, pnpIndexURI, "/repo/packages/b/index.d.ts"))
}

func TestPnpHalfWrittenInstallKeepsThePreviousManifest(t *testing.T) {
	t.Parallel()
	files := pnpRepoFiles("a", "b")
	session, utils := setupPnpSession(t, files, "/repo")
	ctx := context.Background()
	session.DidOpenFile(ctx, pnpIndexURI, 1, files["/repo/src/index.ts"].(string), lsproto.LanguageKindTypeScript)
	assert.Assert(t, programHasFile(t, session, pnpIndexURI, "/repo/packages/b/index.d.ts"))

	// The install has written part of the data so far.
	data := pnpManifestData("a")
	assert.NilError(t, utils.FS().WriteFile("/repo/.pnp.data.json", data[:len(data)/2]))
	session.DidChangeWatchedFiles(ctx, []*lsproto.FileEvent{
		{Type: lsproto.FileChangeTypeChanged, Uri: "file:///repo/.pnp.data.json"},
	})
	assert.Assert(t, programHasFile(t, session, pnpIndexURI, "/repo/packages/b/index.d.ts"))
	session.WaitForBackgroundTasks()
	assert.Assert(t, strings.Contains(utils.Logs(), "Failed to refresh PnP manifest: the Yarn PnP manifest /repo/.pnp.cjs cannot be used: failed to parse JSON PnP data"), utils.Logs())

	// The rest of the install.
	assert.NilError(t, utils.FS().WriteFile("/repo/.pnp.data.json", data))
	session.DidChangeWatchedFiles(ctx, []*lsproto.FileEvent{
		{Type: lsproto.FileChangeTypeChanged, Uri: "file:///repo/.pnp.data.json"},
	})
	assert.Assert(t, programHasFile(t, session, pnpIndexURI, "/repo/packages/a/index.d.ts"))
	assert.Assert(t, !programHasFile(t, session, pnpIndexURI, "/repo/packages/b/index.d.ts"))
}

// A reinstall after git clean -fdx deletes the manifest, and its .pnp.data.json may be written
// before .pnp.cjs is. A refresh in that window must keep the previous API and its watch, so
// that PnP comes back once the install has written .pnp.cjs.
func TestPnpReinstallKeepsThePreviousManifestWhileItIsGone(t *testing.T) {
	t.Parallel()
	files := pnpRepoFiles("a")
	session, utils := setupPnpSession(t, files, "/repo")
	ctx := context.Background()
	session.DidOpenFile(ctx, pnpIndexURI, 1, files["/repo/src/index.ts"].(string), lsproto.LanguageKindTypeScript)
	assert.Assert(t, programHasFile(t, session, pnpIndexURI, "/repo/packages/a/index.d.ts"))

	assert.NilError(t, utils.FS().Remove("/repo/.pnp.cjs"))
	assert.NilError(t, utils.FS().WriteFile("/repo/.pnp.data.json", pnpManifestData("a", "b")))
	session.DidChangeWatchedFiles(ctx, []*lsproto.FileEvent{
		{Type: lsproto.FileChangeTypeDeleted, Uri: "file:///repo/.pnp.cjs"},
		{Type: lsproto.FileChangeTypeCreated, Uri: "file:///repo/.pnp.data.json"},
	})
	assert.Assert(t, programHasFile(t, session, pnpIndexURI, "/repo/packages/a/index.d.ts"))
	session.WaitForBackgroundTasks()
	assert.Assert(t, strings.Contains(utils.Logs(), "Failed to refresh PnP manifest: the Yarn PnP manifest /repo/.pnp.cjs no longer exists"), utils.Logs())
	assert.Assert(t, pnpManifestWatchMatches(t, utils, "/repo/.pnp.cjs"))

	assert.NilError(t, utils.FS().WriteFile("/repo/.pnp.cjs", pnpSplitLoader))
	session.DidChangeWatchedFiles(ctx, []*lsproto.FileEvent{
		{Type: lsproto.FileChangeTypeCreated, Uri: "file:///repo/.pnp.cjs"},
	})
	assert.Assert(t, programHasFile(t, session, pnpIndexURI, "/repo/packages/b/index.d.ts"))
}

// pnpManifestWatchMatches reports whether a glob that the session has the client watch for
// PnP manifest files, and has not taken back, matches path.
func pnpManifestWatchMatches(t *testing.T, utils *projecttestutil.SessionUtils, path string) bool {
	t.Helper()
	unwatched := map[project.WatcherID]bool{}
	for _, call := range utils.Client().UnwatchFilesCalls() {
		unwatched[call.ID] = true
	}
	for _, call := range utils.Client().WatchFilesCalls() {
		if !strings.HasPrefix(string(call.ID), "pnp manifest files") || unwatched[call.ID] {
			continue
		}
		for _, watcher := range call.Watchers {
			pattern, target := "", path
			if watcher.GlobPattern.Pattern != nil {
				pattern = *watcher.GlobPattern.Pattern
			} else {
				relative := watcher.GlobPattern.RelativePattern
				base := lsproto.DocumentUri(*relative.BaseUri.URI).FileName().AsString()
				relativePath, ok := strings.CutPrefix(path, tspath.EnsureTrailingDirectorySeparator(base))
				if !ok {
					continue
				}
				pattern, target = relative.Pattern, relativePath
			}
			g, err := glob.Parse(pattern)
			assert.NilError(t, err, pattern)
			if g.Match(target) {
				return true
			}
		}
	}
	return false
}

func TestPnpManifestAboveTheWorkspaceFolderIsWatched(t *testing.T) {
	t.Parallel()
	files := pnpRepoFiles("a", "b")
	files["/repo/packages/app/tsconfig.json"] = `{"compilerOptions": {"noLib": true, "module": "nodenext"}, "include": ["src"]}`
	files["/repo/packages/app/src/index.ts"] = "import { a } from \"a\";\nexport const value = a;\n"
	session, utils := setupPnpSession(t, files, "/repo/packages/app")
	ctx := context.Background()
	appURI := lsproto.DocumentUri("file:///repo/packages/app/src/index.ts")
	session.DidOpenFile(ctx, appURI, 1, files["/repo/packages/app/src/index.ts"].(string), lsproto.LanguageKindTypeScript)

	assert.Assert(t, programHasFile(t, session, appURI, "/repo/packages/a/index.d.ts"))
	session.WaitForBackgroundTasks()
	for path, watched := range map[string]bool{
		"/repo/.pnp.cjs":                  true,
		"/repo/.pnp.data.json":            true,
		"/repo/packages/app/sub/.pnp.cjs": false,
		"/repo/package.json":              false,
		"/repo/packages/app/src/index.ts": false,
	} {
		assert.Equal(t, pnpManifestWatchMatches(t, utils, path), watched, path)
	}
}
