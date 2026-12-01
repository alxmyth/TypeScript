package pnp

import (
	"strings"
	"testing"

	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/vfs/vfstest"
)

// newVirtualInstancesApi returns the API of a project whose app depends on virtual instances,
// created for the peer dependency it provides, of a workspace, of a portal outside the project
// and of a cache package, of which another package uses a second instance.
func newVirtualInstancesApi(t *testing.T) *PnpApi {
	t.Helper()
	return newVirtualInstancesApiWithCaseSensitivity(t, tspath.CaseSensitive)
}

// newVirtualInstancesApiWithCaseSensitivity is newVirtualInstancesApi for a manifest read from a
// file system with the given case sensitivity.
func newVirtualInstancesApiWithCaseSensitivity(t *testing.T, caseSensitivity tspath.CaseSensitivity) *PnpApi {
	t.Helper()
	manifest, err := parseManifestFromData(virtualInstancesManifest(), "/project", caseSensitivity)
	if err != nil {
		t.Fatalf("failed to initialize PnP manifest: %v", err)
	}
	return newTestPnpApi(nil, manifest)
}

// virtualInstancesManifest returns the manifest data of the project of newVirtualInstancesApi.
func virtualInstancesManifest() string {
	const portal = "portal:../outside/portal-pkg::locator=app%40workspace%3Apackages%2Fapp"
	return `{
		"dependencyTreeRoots": [
			{"name": "app", "reference": "workspace:packages/app"},
			{"name": "@scope/lib", "reference": "workspace:packages/the-lib"},
			{"name": "peer", "reference": "workspace:packages/peer"}
		],
		"enableTopLevelFallback": true,
		"fallbackPool": [["pooled", "npm:1.0.0"]],
		"fallbackExclusionList": [["app", ["workspace:packages/app"]]],
		"packageRegistryData": [
			[null, [[null, {"packageLocation": "./", "packageDependencies": [], "linkType": "SOFT"}]]],
			["app", [["workspace:packages/app", {
				"packageLocation": "./packages/app/",
				"packageDependencies": [
					["@scope/lib", "virtual:2f1e#workspace:packages/the-lib"],
					["aliased", ["real-name", "npm:2.0.0"]],
					["app", "workspace:packages/app"],
					["peer", "workspace:packages/peer"],
					["peer-user", "virtual:2f1e#npm:1.0.0"],
					["plugin", "npm:1.0.0"],
					["portal-pkg", "virtual:3a4b#` + portal + `"]
				],
				"linkType": "SOFT"
			}]]],
			["@scope/lib", [
				["virtual:2f1e#workspace:packages/the-lib", {
					"packageLocation": "./.yarn/__virtual__/@scope-lib-virtual-2f1e/1/packages/the-lib/",
					"packageDependencies": [["@scope/lib", "virtual:2f1e#workspace:packages/the-lib"], ["peer", "workspace:packages/peer"]],
					"packagePeers": ["peer"],
					"linkType": "SOFT"
				}],
				["workspace:packages/the-lib", {
					"packageLocation": "./packages/the-lib/",
					"packageDependencies": [["@scope/lib", "workspace:packages/the-lib"], ["peer", "workspace:packages/peer"]],
					"linkType": "SOFT"
				}]
			]],
			["peer", [["workspace:packages/peer", {"packageLocation": "./packages/peer/", "packageDependencies": [["peer", "workspace:packages/peer"]], "linkType": "SOFT"}]]],
			["portal-pkg", [
				["` + portal + `", {"packageLocation": "../outside/portal-pkg/", "packageDependencies": [["portal-pkg", "` + portal + `"]], "linkType": "SOFT"}],
				["virtual:3a4b#` + portal + `", {
					"packageLocation": "./.yarn/__virtual__/portal-pkg-virtual-3a4b/2/outside/portal-pkg/",
					"packageDependencies": [["peer", "workspace:packages/peer"], ["portal-pkg", "virtual:3a4b#` + portal + `"]],
					"packagePeers": ["peer"],
					"linkType": "SOFT"
				}]
			]],
			["peer-user", [
				["npm:1.0.0", {"packageLocation": "./.yarn/cache/peer-user-npm-1.0.0-0123456789.zip/node_modules/peer-user/", "packageDependencies": [["peer-user", "npm:1.0.0"]], "linkType": "HARD"}],
				["virtual:2f1e#npm:1.0.0", {
					"packageLocation": "./.yarn/__virtual__/peer-user-virtual-2f1e/0/cache/peer-user-npm-1.0.0-0123456789.zip/node_modules/peer-user/",
					"packageDependencies": [["peer", "workspace:packages/peer"], ["peer-user", "virtual:2f1e#npm:1.0.0"]],
					"packagePeers": ["peer"],
					"linkType": "HARD"
				}],
				["virtual:9c9c#npm:1.0.0", {
					"packageLocation": "./.yarn/__virtual__/peer-user-virtual-9c9c/0/cache/peer-user-npm-1.0.0-0123456789.zip/node_modules/peer-user/",
					"packageDependencies": [["peer-user", "virtual:9c9c#npm:1.0.0"]],
					"packagePeers": ["peer"],
					"linkType": "HARD"
				}]
			]],
			["plugin", [["npm:1.0.0", {
				"packageLocation": "./.yarn/cache/plugin-npm-1.0.0-0123456789.zip/node_modules/plugin/",
				"packageDependencies": [["peer-user", "virtual:9c9c#npm:1.0.0"], ["plugin", "npm:1.0.0"]],
				"linkType": "HARD"
			}]]],
			["real-name", [["npm:2.0.0", {"packageLocation": "./.yarn/cache/real-name-npm-2.0.0-0123456789.zip/node_modules/real-name/", "linkType": "HARD"}]]],
			["pooled", [["npm:1.0.0", {"packageLocation": "./.yarn/cache/pooled-npm-1.0.0-0123456789.zip/node_modules/pooled/", "linkType": "HARD"}]]]
		]
	}`
}

func TestDevirtualizeWorkspacePath(t *testing.T) {
	t.Parallel()

	pnpApi := newVirtualInstancesApi(t)
	const virtualLib = "/project/.yarn/__virtual__/@scope-lib-virtual-2f1e/1/packages/the-lib"
	const virtualPeerUser = "/project/.yarn/__virtual__/peer-user-virtual-2f1e/0/cache/peer-user-npm-1.0.0-0123456789.zip/node_modules/peer-user/index.d.ts"
	for path, expected := range map[string]string{
		// Virtual instances of workspaces and portals map to the package's own directory.
		virtualLib:                   "/project/packages/the-lib",
		virtualLib + "/src/index.ts": "/project/packages/the-lib/src/index.ts",
		"/project/.yarn/__virtual__/portal-pkg-virtual-3a4b/2/outside/portal-pkg/index.d.ts": "/outside/portal-pkg/index.d.ts",
		// Cache packages keep their virtual paths, through which their peer dependencies resolve.
		virtualPeerUser: virtualPeerUser,
		// So do paths that no virtual instance owns, and paths that are not virtual.
		virtualLib + "rary/index.ts":           virtualLib + "rary/index.ts",
		"/project/packages/the-lib/index.ts":   "/project/packages/the-lib/index.ts",
		"/elsewhere/__virtual__/x-virtual-1/0": "/elsewhere/__virtual__/x-virtual-1/0",
	} {
		if got := pnpApi.DevirtualizeWorkspacePath(path); got != expected {
			t.Errorf("DevirtualizeWorkspacePath(%q):\nexpected: %s\ngot:      %s", path, expected, got)
		}
	}
}

func TestDevirtualizePackagePathFollowsCaseSensitivity(t *testing.T) {
	t.Parallel()

	virtualLib := newVirtualInstancesApi(t).FindLocator("/project/.yarn/__virtual__/@scope-lib-virtual-2f1e/1/packages/the-lib/src/index.ts")
	if virtualLib == nil {
		t.Fatal("no package owns the virtual instance of @scope/lib")
	}
	// A path that a case-insensitive lookup of the package finds, spelled in another case.
	const path = "/Project/.yarn/__virtual__/@scope-lib-virtual-2f1e/1/packages/The-Lib/src/index.ts"
	for _, tc := range []struct {
		caseSensitivity tspath.CaseSensitivity
		expected        string
	}{
		{tspath.CaseInsensitive, "/project/packages/the-lib/src/index.ts"},
		{tspath.CaseSensitive, path},
	} {
		pnpApi := newVirtualInstancesApiWithCaseSensitivity(t, tc.caseSensitivity)
		if got := pnpApi.devirtualizePackagePath(path, virtualLib); got != tc.expected {
			t.Errorf("devirtualizePackagePath(%q), case-sensitive %v:\nexpected: %s\ngot:      %s", path, tc.caseSensitivity, tc.expected, got)
		}
	}
}

// A manifest found through a symlinked directory resolves package locations from its real
// directory, as Yarn does. Devirtualizing must cut a virtual instance's directory spelled the
// same way, or the workspace keeps its virtual path and has two identities.
func TestDevirtualizeThroughSymlinkedManifestDirectory(t *testing.T) {
	t.Parallel()

	fs := vfstest.FromMap(map[string]any{
		"/real/project/.pnp.cjs": "",
		"/real/project/.pnp.data.json": `{
			"dependencyTreeRoots": [
				{"name": "app", "reference": "workspace:packages/app"},
				{"name": "@scope/lib", "reference": "workspace:packages/the-lib"}
			],
			"packageRegistryData": [
				["app", [["workspace:packages/app", {"packageLocation": "./packages/app/", "packageDependencies": [["app", "workspace:packages/app"], ["@scope/lib", "virtual:2f1e#workspace:packages/the-lib"]], "linkType": "SOFT"}]]],
				["@scope/lib", [
					["workspace:packages/the-lib", {"packageLocation": "./packages/the-lib/", "packageDependencies": [["@scope/lib", "workspace:packages/the-lib"]], "linkType": "SOFT"}],
					["virtual:2f1e#workspace:packages/the-lib", {"packageLocation": "./.yarn/__virtual__/@scope-lib-virtual-2f1e/1/packages/the-lib/", "packageDependencies": [["@scope/lib", "virtual:2f1e#workspace:packages/the-lib"]], "linkType": "SOFT"}]
				]]
			]
		}`,
		"/real/project/packages/app/index.ts": "",
		"/links/project":                      vfstest.Symlink("/real/project"),
	}, tspath.CaseSensitive)
	pnpApi := InitPnpApi(fs, "/links/project/packages/app")
	if pnpApi == nil {
		t.Fatal("no PnP manifest found from /links/project")
	}

	const virtualLib = "/real/project/.yarn/__virtual__/@scope-lib-virtual-2f1e/1/packages/the-lib"
	if resolved, err := pnpApi.ResolveToUnqualified("@scope/lib", "/real/project/packages/app/index.ts"); err != nil || resolved != virtualLib {
		t.Fatalf("@scope/lib from the app: expected %s, got %q, %v", virtualLib, resolved, err)
	}
	if got := pnpApi.DevirtualizeWorkspacePath(virtualLib + "/index.d.ts"); got != "/real/project/packages/the-lib/index.d.ts" {
		t.Errorf("DevirtualizeWorkspacePath: expected /real/project/packages/the-lib/index.d.ts, got %s", got)
	}
	if got := pnpApi.FindPackageDirectory("/real/project/packages/the-lib/index.d.ts"); got != "/real/project/packages/the-lib" {
		t.Errorf("FindPackageDirectory: expected /real/project/packages/the-lib, got %s", got)
	}
}

func TestGetDependencyNameMatchesVirtualInstances(t *testing.T) {
	t.Parallel()

	pnpApi := newVirtualInstancesApi(t)
	const app = "/project/packages/app/index.ts"
	const plugin = "/project/.yarn/cache/plugin-npm-1.0.0-0123456789.zip/node_modules/plugin/index.js"
	const peerUser = "/project/.yarn/__virtual__/peer-user-virtual-%s/0/cache/peer-user-npm-1.0.0-0123456789.zip/node_modules/peer-user/index.d.ts"
	for _, tc := range []struct {
		from, to string
		expected string
	}{
		// A dependency on a virtual instance of a workspace or portal names the package at its
		// own path, which the resolver uses, and at the instance's path.
		{app, "/project/packages/the-lib/index.d.ts", "@scope/lib"},
		{app, "/project/.yarn/__virtual__/@scope-lib-virtual-2f1e/1/packages/the-lib/index.d.ts", "@scope/lib"},
		{app, "/outside/portal-pkg/index.d.ts", "portal-pkg"},
		// A cache package is the instance the dependency names, not another instance or its base.
		{app, strings.Replace(peerUser, "%s", "2f1e", 1), "peer-user"},
		{app, strings.Replace(peerUser, "%s", "9c9c", 1), ""},
		{app, "/project/.yarn/cache/peer-user-npm-1.0.0-0123456789.zip/node_modules/peer-user/index.d.ts", ""},
		{plugin, strings.Replace(peerUser, "%s", "9c9c", 1), "peer-user"},
		// An alias names the package under the alias.
		{app, "/project/.yarn/cache/real-name-npm-2.0.0-0123456789.zip/node_modules/real-name/index.d.ts", "aliased"},
		// A package names itself through the dependency Yarn adds on it.
		{app, "/project/packages/app/other.ts", "app"},
		{"/project/packages/the-lib/index.ts", "/project/packages/peer/index.d.ts", "peer"},
		// Only declared dependencies count, not what the fallbacks provide.
		{app, "/project/.yarn/cache/pooled-npm-1.0.0-0123456789.zip/node_modules/pooled/index.d.ts", ""},
		{plugin, "/project/.yarn/cache/pooled-npm-1.0.0-0123456789.zip/node_modules/pooled/index.d.ts", ""},
		{plugin, "/project/packages/the-lib/index.d.ts", ""},
	} {
		from, to := pnpApi.FindLocator(tc.from), pnpApi.FindLocator(tc.to)
		if from == nil || to == nil {
			t.Fatalf("no package owns %s or %s", tc.from, tc.to)
		}
		if got := pnpApi.GetDependencyName(from, to); got != tc.expected {
			t.Errorf("GetDependencyName(%s, %s): expected %q, got %q", tc.from, tc.to, tc.expected, got)
		}
		if got := pnpApi.IsImportable(tc.from, tc.to); got != (tc.expected != "") {
			t.Errorf("IsImportable(%s, %s): expected %v, got %v", tc.from, tc.to, tc.expected != "", got)
		}
	}

	// Nothing is importable from or to a file that no package owns.
	const outside = "/elsewhere/index.ts"
	if pnpApi.IsImportable(outside, app) || pnpApi.IsImportable(app, outside) {
		t.Errorf("expected nothing to be importable from or to %s", outside)
	}
}
