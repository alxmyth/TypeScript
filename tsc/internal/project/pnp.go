package project

import (
	"github.com/microsoft/TypeScript/tsc/internal/pnp"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
)

// pnpManifestNames matches the files of a PnP manifest: Yarn writes .pnp.cjs, and with it
// .pnp.data.json when the loader does not inline the data.
const pnpManifestNames = "{.pnp.cjs,.pnp.data.json}"

// pnpManifestFolder returns the folder whose PnP manifest files a snapshot watches, or ""
// without a manifest.
func pnpManifestFolder(pnpApi *pnp.PnpApi) tspath.RootedDirectoryPath {
	if pnpApi == nil {
		return ""
	}
	return tspath.RootedFilePathFromAbsolute(pnpApi.GetManifestPath()).Directory()
}

// pnpManifestWatchFor returns the manifest watch of a snapshot that watches folder: watch
// itself if it watches the same folder. A copy computes its watchers again, and gets a new
// ID if the session has not computed those of watch yet; the session then registers the same
// globs again, after unregistering them, which leaves the client a moment without them, in
// which the manifest events of an install are lost.
func pnpManifestWatchFor(watch *WatchedFiles[tspath.RootedDirectoryPath], folder tspath.RootedDirectoryPath) *WatchedFiles[tspath.RootedDirectoryPath] {
	if watch == nil {
		return nil
	}
	watch.mu.RLock()
	unchanged := watch.input == folder
	watch.mu.RUnlock()
	if unchanged {
		return watch
	}
	return watch.Clone(folder)
}

// pnpManifestGlobMapper watches the manifest files of a folder, without its subfolders. The
// folder of the manifest is above the workspace folder when the editor opened a project in a
// subfolder of the Yarn project.
func pnpManifestGlobMapper(workspaceDirectory tspath.RootedDirectoryPath, caseSensitivity tspath.CaseSensitivity) func(folder tspath.RootedDirectoryPath) PatternsAndIgnored {
	workspacePath := caseSensitivity.PathKey(workspaceDirectory.AsPath())
	return func(folder tspath.RootedDirectoryPath) PatternsAndIgnored {
		var result PatternsAndIgnored
		if folder == "" {
			return result
		}
		if workspacePath.ContainsPath(caseSensitivity.PathKey(folder.AsPath())) {
			result.patternsInsideWorkspace = []string{tspath.CombinePaths(folder.AsString(), pnpManifestNames)}
		} else {
			result.patternsOutsideWorkspace = []relativeGlob{{directory: folder, pattern: pnpManifestNames}}
		}
		return result
	}
}
