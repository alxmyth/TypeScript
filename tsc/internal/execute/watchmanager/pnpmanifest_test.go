package watchmanager

import (
	"strings"
	"testing"

	"github.com/microsoft/TypeScript/tsc/internal/pnp"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/vfs"
	"github.com/microsoft/TypeScript/tsc/internal/vfs/vfstest"
	"gotest.tools/v3/assert"
)

const (
	testManifest     = "/p/.pnp.cjs"
	testManifestData = "/p/.pnp.data.json"
	testImporter     = "/p/src/index.ts"
)

// testPnpData is the data of a manifest in which the project at /p depends on dep when withDep is set.
func testPnpData(withDep bool) string {
	dependencies := ""
	if withDep {
		dependencies = `["dep", "npm:1.0.0"]`
	}
	return `{"dependencyTreeRoots": [{"name": "project", "reference": "workspace:."}], "ignorePatternData": null, ` +
		`"enableTopLevelFallback": false, "fallbackPool": [], "fallbackExclusionList": [], "packageRegistryData": [` +
		`["project", [["workspace:.", {"packageLocation": "./", "packageDependencies": [` + dependencies + `]}]]], ` +
		`["dep", [["npm:1.0.0", {"packageLocation": "./.yarn/unplugged/dep/", "packageDependencies": []}]]]]}`
}

// testSplitManifest is a manifest that keeps its data in .pnp.data.json, as Yarn writes it with pnpEnableInlining: false.
func testSplitManifest(withDep bool) map[string]string {
	return map[string]string{testManifest: "module.exports = {};", testManifestData: testPnpData(withDep)}
}

func resolvesDep(api *pnp.PnpApi) bool {
	_, err := api.ResolveToUnqualified("dep", testImporter)
	return err == nil
}

func writeTestFile(t *testing.T, fs vfs.FS, path string, content string) {
	t.Helper()
	assert.NilError(t, fs.WriteFile(tspath.RootedFilePath(path), content))
}

// assertKeptManifestWarning checks that warnings is the one warning that the manifest at /p cannot be used, for a
// reason that contains reason, while the previous manifest stays in use.
func assertKeptManifestWarning(t *testing.T, warnings string, reason string) {
	t.Helper()
	const prefix = "Warning: the Yarn PnP manifest /p/.pnp.cjs cannot be used: "
	const suffix = "; modules resolve with the previous manifest until it can be read.\n"
	assert.Assert(t, strings.HasPrefix(warnings, prefix) && strings.HasSuffix(warnings, suffix) && strings.Count(warnings, "\n") == 1, warnings)
	assert.Assert(t, strings.Contains(warnings, reason), warnings)
}

func newTestPnpManifest(t *testing.T, fs vfs.FS) *PnpManifest {
	t.Helper()
	api := pnp.InitPnpApi(fs, "/p")
	assert.Assert(t, api != nil)
	manifest := NewPnpManifest(fs, api)
	// The first build reads the manifest, after the stamps were taken.
	assert.NilError(t, api.ManifestError())
	return manifest
}

// TestPnpManifestReloadsOnlyChangedManifests verifies that Update, which watch sessions call in every cycle whatever the
// events, reads the manifest only when one of its two files changed since the last read, and that Changed tells the
// same.
func TestPnpManifestReloadsOnlyChangedManifests(t *testing.T) {
	t.Parallel()
	fs := vfstest.FromMap(testSplitManifest(false), tspath.CaseSensitive)
	manifest := newTestPnpManifest(t, fs)
	api := manifest.Api()
	var warnings strings.Builder

	assert.Assert(t, !manifest.Changed(fs))
	assert.Equal(t, manifest.Update(fs, &warnings), tspath.RootedFilePath(""))
	assert.Assert(t, manifest.Api() == api)

	writeTestFile(t, fs, testManifestData, testPnpData(true))
	assert.Assert(t, manifest.Changed(fs))
	assert.Assert(t, manifest.Api() == api, "Changed must not read the manifest")
	assert.Equal(t, manifest.Update(fs, &warnings), tspath.RootedFilePath(testManifestData))
	assert.Assert(t, resolvesDep(manifest.Api()))
	assert.Assert(t, !resolvesDep(api), "the old API must not change")

	api = manifest.Api()
	assert.Assert(t, !manifest.Changed(fs))
	assert.Equal(t, manifest.Update(fs, &warnings), tspath.RootedFilePath(""))
	assert.Assert(t, manifest.Api() == api)

	writeTestFile(t, fs, testManifest, "module.exports = {}; // rewritten")
	assert.Equal(t, manifest.Update(fs, &warnings), tspath.RootedFilePath(testManifest))
	assert.Assert(t, manifest.Api() != api, "a new .pnp.cjs makes Update read the manifest again")
	assert.Equal(t, warnings.String(), "")
}

// TestPnpManifestKeepsApiWhileManifestCannotBeRead verifies that a manifest that is cut short, as when it is read
// while Yarn writes it, or that is missing, never replaces the API, and that the next readable version does.
func TestPnpManifestKeepsApiWhileManifestCannotBeRead(t *testing.T) {
	t.Parallel()
	fs := vfstest.FromMap(testSplitManifest(true), tspath.CaseSensitive)
	manifest := newTestPnpManifest(t, fs)
	api := manifest.Api()
	var warnings strings.Builder

	full := testPnpData(false)
	writeTestFile(t, fs, testManifestData, full[:len(full)/2])
	assert.Equal(t, manifest.Update(fs, &warnings), tspath.RootedFilePath(""))
	assert.Assert(t, manifest.Api() == api)
	assert.Assert(t, resolvesDep(manifest.Api()))
	assertKeptManifestWarning(t, warnings.String(), "failed to parse JSON PnP data")

	// Until the broken manifest changes, later cycles neither read it nor warn again.
	warnings.Reset()
	assert.Equal(t, manifest.Update(fs, &warnings), tspath.RootedFilePath(""))
	assert.Equal(t, warnings.String(), "")
	assert.Assert(t, manifest.Api() == api)

	warnings.Reset()
	assert.NilError(t, fs.Remove(testManifestData))
	assert.Equal(t, manifest.Update(fs, &warnings), tspath.RootedFilePath(""))
	assert.Assert(t, manifest.Api() == api)
	assertKeptManifestWarning(t, warnings.String(), "failed to locate the PnP data payload")

	writeTestFile(t, fs, testManifestData, full)
	assert.Equal(t, manifest.Update(fs, &warnings), tspath.RootedFilePath(testManifestData))
	assert.Assert(t, !resolvesDep(manifest.Api()))

	api = manifest.Api()
	warnings.Reset()
	assert.NilError(t, fs.Remove(testManifest))
	assert.Equal(t, manifest.Update(fs, &warnings), tspath.RootedFilePath(""))
	assert.Assert(t, manifest.Api() == api)
	assert.Equal(t, warnings.String(), "Warning: the Yarn PnP manifest /p/.pnp.cjs does not exist; modules resolve with the previous manifest until it can be read.\n")
}
