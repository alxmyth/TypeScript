package pnp

import (
	"strings"

	"github.com/microsoft/TypeScript/tsc/internal/diagnostics"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/vfs"
)

// InitPnpApi returns the API of the manifest of the closest folder at or above filePath that
// has a .pnp.cjs, or nil if there is none. It only looks for the manifest, which is read
// when a path first needs it.
func InitPnpApi(fs vfs.FS, filePath string) *PnpApi {
	pnpApi := &PnpApi{fs: fs, url: filePath}

	manifestDir, err := pnpApi.findClosestPnpManifest()
	if err == nil {
		pnpApi.dirPath = manifestDir
		return pnpApi
	}

	return nil
}

func IsPnpLoaderFile(path string) bool {
	return strings.HasSuffix(path, ".pnp.cjs")
}

// IsPnpManifestFile reports whether path is a file of a Yarn PnP manifest: the .pnp.cjs
// loader, or the .pnp.data.json that holds the data when the loader does not inline it.
func IsPnpManifestFile(path string) bool {
	switch tspath.GetBaseFileName(path) {
	case ".pnp.cjs", ".pnp.data.json":
		return true
	}
	return false
}

// manifestError reports a manifest that cannot be used, for the reason given.
func manifestError(manifestDir string, reason string) *PnpError {
	return &PnpError{
		Message: diagnostics.The_Yarn_PnP_manifest_0_cannot_be_used_Colon_1,
		Args:    []any{tspath.CombinePaths(manifestDir, ".pnp.cjs"), reason},
	}
}

// IsManifestError reports whether the error is about the manifest itself, which cannot be
// read, rather than about the import being resolved.
func (e *PnpError) IsManifestError() bool {
	return e.Message == diagnostics.The_Yarn_PnP_manifest_0_cannot_be_used_Colon_1
}
