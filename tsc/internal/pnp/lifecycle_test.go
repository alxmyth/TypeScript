package pnp

import (
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/vfs"
	"github.com/microsoft/TypeScript/tsc/internal/vfs/vfstest"
)

// splitLoader is a .pnp.cjs that does not inline its data, which Yarn then writes to
// .pnp.data.json.
const splitLoader = "module.exports = {};\n"

// manifestData returns the data of a manifest whose top-level package depends on each of deps
// ("name@reference") and has a package at "./<name>/" for each of packages.
func manifestData(deps []string, packages []string) string {
	var dependencies []string
	for _, dep := range deps {
		name, reference, _ := strings.Cut(dep, "@")
		dependencies = append(dependencies, `["`+name+`", "`+reference+`"]`)
	}
	registry := []string{`[null, [[null, {"packageLocation": "./", "packageDependencies": [` + strings.Join(dependencies, ", ") + `], "linkType": "SOFT"}]]]`}
	for _, pkg := range packages {
		name, reference, _ := strings.Cut(pkg, "@")
		registry = append(registry, `["`+name+`", [["`+reference+`", {"packageLocation": "./`+name+`/", "packageDependencies": [["`+name+`", "`+reference+`"]], "linkType": "HARD"}]]]`)
	}
	return `{
  "dependencyTreeRoots": [{"name": null, "reference": null}],
  "enableTopLevelFallback": true,
  "fallbackPool": [["pooled", "npm:1.0.0"]],
  "fallbackExclusionList": [],
  "packageRegistryData": [` + strings.Join(registry, ",\n") + `]
}`
}

// readCountingFS counts the manifest files read.
type readCountingFS struct {
	vfs.FS
	reads atomic.Int32
}

func (f *readCountingFS) ReadFile(path tspath.RootedFilePath) (string, bool) {
	if IsPnpManifestFile(path.AsString()) {
		f.reads.Add(1)
	}
	return f.FS.ReadFile(path)
}

// unreadableFS fails to read the files in unreadable, which still exist, as when their
// permissions deny it.
type unreadableFS struct {
	vfs.FS
	unreadable map[string]bool
}

func (f *unreadableFS) ReadFile(path tspath.RootedFilePath) (string, bool) {
	if f.unreadable[path.AsString()] {
		return "", false
	}
	return f.FS.ReadFile(path)
}

func TestIsPnpManifestFile(t *testing.T) {
	t.Parallel()
	for path, expected := range map[string]bool{
		"/p/.pnp.cjs":          true,
		"/p/.pnp.data.json":    true,
		"/p/.pnp.loader.mjs":   false,
		"/p/src/pnp.data.json": false,
	} {
		if got := IsPnpManifestFile(path); got != expected {
			t.Errorf("IsPnpManifestFile(%q): expected %v, got %v", path, expected, got)
		}
	}
}

func TestManifestIsReadOnFirstUse(t *testing.T) {
	t.Parallel()
	fs := &readCountingFS{FS: vfstest.FromMap(map[string]string{
		"/p/.pnp.cjs":       splitLoader,
		"/p/.pnp.data.json": manifestData([]string{"dep@npm:1.0.0"}, []string{"dep@npm:1.0.0"}),
	}, tspath.CaseSensitive)}
	api := InitPnpApi(fs, "/p/packages/app")
	if api == nil {
		t.Fatal("expected a PnP API")
	}
	if reads := fs.reads.Load(); reads != 0 {
		t.Fatalf("expected InitPnpApi to read no manifest file, read %d", reads)
	}
	if path, err := api.ResolveToUnqualified("dep", "/p/src"); err != nil || path != "/p/dep" {
		t.Fatalf("unexpected resolution %q, %v", path, err)
	}
	reads := fs.reads.Load()
	if reads == 0 {
		t.Fatal("expected the manifest to be read on first use")
	}
	api.FindLocator("/p/src/index.ts")
	if fs.reads.Load() != reads {
		t.Errorf("expected the manifest to be read only once")
	}
}

func TestUnusableManifestIsReportedNotIgnored(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name   string
		files  map[string]string
		reason string
	}{
		{
			name:   "data file missing",
			files:  map[string]string{"/p/.pnp.cjs": splitLoader},
			reason: "failed to locate the PnP data payload",
		},
		{
			name:   "data file cut short",
			files:  map[string]string{"/p/.pnp.cjs": splitLoader, "/p/.pnp.data.json": manifestData(nil, nil)[:40]},
			reason: "failed to parse JSON PnP data",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			api := InitPnpApi(vfstest.FromMap(test.files, tspath.CaseSensitive), "/p")
			if api == nil {
				t.Fatal("expected an API for a manifest that cannot be read, not none")
			}
			// The project resolves through its manifest, which reports why it cannot be used,
			// rather than through node_modules folders.
			if !api.IsPathManaged("/p/src") {
				t.Error("expected the project to stay managed by its manifest")
			}
			_, err := api.ResolveToUnqualified("dep", "/p/src")
			if err == nil || !err.IsManifestError() {
				t.Fatalf("expected a manifest error, got %v", err)
			}
			if err.Args[0] != "/p/.pnp.cjs" || !strings.Contains(err.Args[1].(string), test.reason) {
				t.Errorf("expected the error to name the manifest and %q, got %v", test.reason, err.Args)
			}
			if manifestErr := api.ManifestError(); manifestErr == nil || !strings.Contains(manifestErr.Error(), "/p/.pnp.cjs cannot be used") || !strings.Contains(manifestErr.Error(), test.reason) {
				t.Errorf("expected ManifestError to name the manifest and %q, got %v", test.reason, manifestErr)
			}
		})
	}
}

func TestRefreshManifestLeavesTheAPIUnchanged(t *testing.T) {
	t.Parallel()
	fs := vfstest.FromMap(map[string]string{
		"/p/.pnp.cjs":       splitLoader,
		"/p/.pnp.data.json": manifestData([]string{"old@npm:1.0.0"}, []string{"old@npm:1.0.0"}),
	}, tspath.CaseSensitive)
	api := InitPnpApi(fs, "/p")
	if path, _ := api.ResolveToUnqualified("old", "/p/src"); path != "/p/old" {
		t.Fatalf("unexpected resolution %q", path)
	}

	if err := fs.WriteFile("/p/.pnp.data.json", manifestData([]string{"added@npm:1.0.0"}, []string{"added@npm:1.0.0"})); err != nil {
		t.Fatal(err)
	}
	refreshed, err := api.RefreshManifest()
	if err != nil || refreshed == nil {
		t.Fatalf("expected a refreshed API, got %v, %v", refreshed, err)
	}
	if path, err := refreshed.ResolveToUnqualified("added", "/p/src"); err != nil || path != "/p/added" {
		t.Errorf("expected the refreshed API to read the new manifest, got %q, %v", path, err)
	}
	// Requests on older snapshots keep using the API they started with.
	if path, err := api.ResolveToUnqualified("old", "/p/src"); err != nil || path != "/p/old" {
		t.Errorf("expected the original API to keep the old manifest, got %q, %v", path, err)
	}

	// An install after git clean -fdx deletes the manifest for a while. A refresh then must
	// fail, so that the caller keeps the API it has, rather than turn PnP off.
	if err := fs.Remove("/p/.pnp.cjs"); err != nil {
		t.Fatal(err)
	}
	if gone, err := refreshed.RefreshManifest(); gone != nil || err == nil || !strings.Contains(err.Error(), "/p/.pnp.cjs no longer exists") {
		t.Errorf("expected the refresh to fail, naming the deleted manifest, got %v, %v", gone, err)
	}
	if path, err := refreshed.ResolveToUnqualified("added", "/p/src"); err != nil || path != "/p/added" {
		t.Errorf("expected the API to keep the manifest it read, got %q, %v", path, err)
	}

	// Once the install writes the manifest again, a refresh reads it.
	if err := fs.WriteFile("/p/.pnp.cjs", splitLoader); err != nil {
		t.Fatal(err)
	}
	back, err := refreshed.RefreshManifest()
	if err != nil || back == nil {
		t.Fatalf("expected a refreshed API, got %v, %v", back, err)
	}
	if path, err := back.ResolveToUnqualified("added", "/p/src"); err != nil || path != "/p/added" {
		t.Errorf("expected the new API to read the manifest written again, got %q, %v", path, err)
	}
}

// An install writes .pnp.cjs and .pnp.data.json separately. A refresh during one, or after
// one that failed, must keep the manifest read before rather than pass a failed or partial
// read off as a manifest with no packages.
func TestRefreshKeepsTheLastGoodManifest(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name       string
		content    string
		unreadable bool
		reason     string
	}{
		{name: "data file unreadable", content: manifestData(nil, nil), unreadable: true, reason: "failed to locate the PnP data payload"},
		{name: "data file empty", content: "", reason: "failed to parse JSON PnP data"},
		{name: "data file cut short", content: manifestData([]string{"dep@npm:1.0.0"}, nil)[:60], reason: "failed to parse JSON PnP data"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			fs := &unreadableFS{FS: vfstest.FromMap(map[string]string{
				"/p/.pnp.cjs":       splitLoader,
				"/p/.pnp.data.json": manifestData([]string{"dep@npm:1.0.0"}, []string{"dep@npm:1.0.0"}),
			}, tspath.CaseSensitive), unreadable: map[string]bool{}}
			api := InitPnpApi(fs, "/p")
			if path, err := api.ResolveToUnqualified("dep", "/p/src"); err != nil || path != "/p/dep" {
				t.Fatalf("unexpected resolution %q, %v", path, err)
			}

			if err := fs.WriteFile("/p/.pnp.data.json", test.content); err != nil {
				t.Fatal(err)
			}
			fs.unreadable["/p/.pnp.data.json"] = test.unreadable
			refreshed, err := api.RefreshManifest()
			if refreshed != nil || err == nil || !strings.Contains(err.Error(), "/p/.pnp.cjs cannot be used") || !strings.Contains(err.Error(), test.reason) {
				t.Fatalf("expected the refresh to fail, naming the manifest and %q, got %v, %v", test.reason, refreshed, err)
			}
			if path, err := api.ResolveToUnqualified("dep", "/p/src"); err != nil || path != "/p/dep" {
				t.Errorf("expected the original API to keep the manifest it read, got %q, %v", path, err)
			}

			// Once the install is done, a refresh reads the new manifest.
			fs.unreadable["/p/.pnp.data.json"] = false
			if err := fs.WriteFile("/p/.pnp.data.json", manifestData([]string{"dep@npm:1.0.0", "other@npm:1.0.0"}, []string{"dep@npm:1.0.0", "other@npm:1.0.0"})); err != nil {
				t.Fatal(err)
			}
			refreshed, err = api.RefreshManifest()
			if err != nil || refreshed == nil {
				t.Fatalf("expected a refreshed API, got %v, %v", refreshed, err)
			}
			if path, err := refreshed.ResolveToUnqualified("other", "/p/src"); err != nil || path != "/p/other" {
				t.Errorf("expected the new manifest to resolve other, got %q, %v", path, err)
			}
		})
	}

	// A manifest that the API has not read is reported when a path first needs it, as when
	// the API is created.
	t.Run("manifest not read before", func(t *testing.T) {
		t.Parallel()
		fs := vfstest.FromMap(map[string]string{
			"/p/.pnp.cjs":       splitLoader,
			"/p/.pnp.data.json": manifestData([]string{"dep@npm:1.0.0"}, []string{"dep@npm:1.0.0"}),
		}, tspath.CaseSensitive)
		api := InitPnpApi(fs, "/p")
		if err := fs.WriteFile("/p/.pnp.data.json", manifestData(nil, nil)[:40]); err != nil {
			t.Fatal(err)
		}
		refreshed, err := api.RefreshManifest()
		if err != nil || refreshed == nil {
			t.Fatalf("expected an API that reports the manifest when a path needs it, got %v, %v", refreshed, err)
		}
		if _, resolveErr := refreshed.ResolveToUnqualified("dep", "/p/src"); resolveErr == nil || !resolveErr.IsManifestError() {
			t.Errorf("expected a manifest error, got %v", resolveErr)
		}
	})
}

// Concurrent first uses read the manifest once, and refreshes leave the API they start from
// unchanged; run with -race.
func TestConcurrentLookupsAndRefresh(t *testing.T) {
	t.Parallel()
	fs := vfstest.FromMap(map[string]string{
		"/p/.pnp.cjs":       splitLoader,
		"/p/.pnp.data.json": manifestData([]string{"dep@npm:1.0.0"}, []string{"dep@npm:1.0.0"}),
	}, tspath.CaseSensitive)
	api := InitPnpApi(fs, "/p")
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if path, err := api.ResolveToUnqualified("dep", "/p/src"); err != nil || path != "/p/dep" {
				t.Errorf("unexpected resolution %q, %v", path, err)
			}
			api.FindLocator("/p/dep/index.js")
		})
		wg.Go(func() {
			if refreshed, err := api.RefreshManifest(); err != nil || refreshed == nil {
				t.Errorf("unexpected refresh %v, %v", refreshed, err)
			}
		})
	}
	wg.Wait()
}
