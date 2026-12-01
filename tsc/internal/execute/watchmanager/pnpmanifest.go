package watchmanager

import (
	"fmt"
	"io"

	"github.com/microsoft/TypeScript/tsc/internal/pnp"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/vfs"
)

// PnpManifest holds the Yarn PnP API that a watch session resolves modules with, and replaces it when Yarn rewrites the
// manifest it was read from. The API is replaced rather than changed, so programs built with the old one stay valid.
type PnpManifest struct {
	api *pnp.PnpApi
	dir tspath.RootedDirectoryPath
	// files are .pnp.cjs and .pnp.data.json. With pnpEnableInlining: false, Yarn keeps the data in the second one and
	// leaves the first one alone when its content is unchanged, so an install may rewrite only the data file.
	files [2]tspath.RootedFilePath
	// stamps describe the files as they were before the read that api came from.
	stamps [2]fileStamp
	// failedStamps describe the files as they were before the last read that failed, if readFailed: a broken manifest
	// can be large, and is read again only once it changes.
	failedStamps [2]fileStamp
	readFailed   bool
}

type fileStamp struct {
	exists  bool
	modTime int64
	size    int64
}

// NewPnpManifest returns nil when api is nil: a session that starts without a manifest has none to reload. The API
// reads its manifest lazily, on first use, so the stamps taken here come before that read.
func NewPnpManifest(fs vfs.FS, api *pnp.PnpApi) *PnpManifest {
	if api == nil {
		return nil
	}
	manifest := tspath.RootedFilePathFromAbsolute(api.GetManifestPath())
	dir := manifest.Directory()
	m := &PnpManifest{
		api:   api,
		dir:   dir,
		files: [2]tspath.RootedFilePath{manifest, dir.ResolveFile(".pnp.data.json")},
	}
	m.stamps = m.stat(fs)
	return m
}

// Api returns the API to resolve modules with, or nil without a manifest.
func (m *PnpManifest) Api() *pnp.PnpApi {
	if m == nil {
		return nil
	}
	return m.api
}

// Dir returns the directory that holds the manifest files, which a watch session watches, or "" without one.
func (m *PnpManifest) Dir() tspath.RootedDirectoryPath {
	if m == nil {
		return ""
	}
	return m.dir
}

// Changed reports whether Update would read the manifest: whether its files changed since the API was read from them.
func (m *PnpManifest) Changed(fs vfs.FS) bool {
	return m.Dir() != "" && m.stat(fs) != m.stamps
}

// Update loads a new API when a manifest file changed since the API was read. Watch sessions call it in every cycle,
// whatever the events: a manifest may change while no watch can see it, as during the first build. It returns the
// manifest file whose change replaced the API, or "" when the API stays. Call it only between builds, which read the
// API without a lock. A manifest that cannot be read, say because Yarn is still writing it, keeps the old API, and an
// Update after its next change reads it again.
func (m *PnpManifest) Update(fs vfs.FS, warn io.Writer) tspath.RootedFilePath {
	if m.Dir() == "" {
		return ""
	}
	stamps := m.stat(fs)
	// Only a write makes an unreadable manifest readable, and a write changes the stamps.
	if stamps == m.stamps || m.readFailed && stamps == m.failedStamps {
		return ""
	}
	var changedFile tspath.RootedFilePath
	for i, stamp := range stamps {
		if stamp != m.stamps[i] {
			changedFile = m.files[i]
		}
	}
	api, err := LoadPnpApi(fs, m.dir)
	if err != nil {
		m.readFailed, m.failedStamps = true, stamps
		fmt.Fprintf(warn, "Warning: %v; modules resolve with the previous manifest until it can be read.\n", err)
		return ""
	}
	// The stamps were taken before the read: a write that lands during it changes them again.
	m.api, m.stamps, m.readFailed = api, stamps, false
	return changedFile
}

// LoadPnpApi reads the Yarn PnP manifest in dir into a new API. A manifest that is missing or cannot be parsed is an
// error, never an empty manifest.
func LoadPnpApi(fs vfs.FS, dir tspath.RootedDirectoryPath) (*pnp.PnpApi, error) {
	manifest := dir.ResolveFile(".pnp.cjs")
	api := pnp.InitPnpApi(fs, dir.AsString())
	if api == nil {
		return nil, fmt.Errorf("the Yarn PnP manifest %s does not exist", manifest)
	}
	// InitPnpApi reads nothing. Read now, so that an unusable manifest keeps the previous API instead of replacing it
	// with one whose every resolution fails.
	if err := api.ManifestError(); err != nil {
		return nil, err
	}
	return api, nil
}

func (m *PnpManifest) stat(fs vfs.FS) [2]fileStamp {
	var stamps [2]fileStamp
	for i, file := range m.files {
		if info := fs.Stat(file.AsPath()); info != nil {
			stamps[i] = fileStamp{exists: true, modTime: info.ModTime().UnixNano(), size: info.Size()}
		}
	}
	return stamps
}
