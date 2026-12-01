package watchmanager

import (
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/vfs/pnpvfs"
)

// PhysicalPath returns the path at which the OS reports changes to path, and whether anything there can change.
//
// Yarn PnP serves the contents of zip archives and of __virtual__ folders as ordinary paths. A __virtual__ path is an
// alias of a path elsewhere, which is where changes happen. A path inside an archive never changes: Yarn names each
// archive after its contents, and an install adds or removes whole archives while it rewrites the manifest.
func PhysicalPath(path tspath.RootedPath) (physical tspath.RootedPath, mutable bool) {
	if resolved := pnpvfs.ResolveVirtual(path.AsString()); resolved != path.AsString() {
		path = tspath.RootedPathFromAbsolute(resolved)
	}
	return path, !tspath.IsZipPath(path.AsString())
}
