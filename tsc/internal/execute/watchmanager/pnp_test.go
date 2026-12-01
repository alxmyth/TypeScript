package watchmanager

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/vfs/osvfs"
	"github.com/microsoft/TypeScript/tsc/internal/vfs/pnpvfs"
	"gotest.tools/v3/assert"
)

// TestResolveDesiredDirsWithoutPnpWatchesZipNames verifies that outside PnP a directory whose name ends in .zip is an
// ordinary directory and is watched.
func TestResolveDesiredDirsWithoutPnpWatchesZipNames(t *testing.T) {
	t.Parallel()

	wm := NewWatchManager(io.Discard, func(tspath.RootedDirectoryPath) bool { return true }, caseSensitiveOpts)

	resolved := wm.ResolveDesiredDirs(map[tspath.RootedDirectoryPath]bool{"/repo/assets.zip/src": false})

	assert.DeepEqual(t, resolved, map[tspath.RootedDirectoryPath]bool{"/repo/assets.zip/src": false})
}

// statWatchBackend fails a batch, as fswatch does, when any directory in it is not a directory on disk.
type statWatchBackend struct {
	watched []string
}

func (b *statWatchBackend) WatchDirectories(requests []WatchDirectoryRequest) ([]io.Closer, error) {
	for _, request := range requests {
		if info, err := os.Stat(request.Dir.AsString()); err != nil || !info.IsDir() {
			return nil, fmt.Errorf("cannot watch %s", request.Dir)
		}
	}
	closers := make([]io.Closer, len(requests))
	for i, request := range requests {
		b.watched = append(b.watched, request.Dir.AsString())
		closers[i] = io.NopCloser(strings.NewReader(""))
	}
	return closers, nil
}

// TestReconcileWatchesUnderPnpFS runs the watch set of a PnP project through the real pnpvfs, which serves an archive
// and a __virtual__ folder as directories, against a backend that, like the OS, can watch only real directories.
func TestReconcileWatchesUnderPnpFS(t *testing.T) {
	t.Parallel()

	root, err := filepath.EvalSymlinks(t.TempDir())
	assert.NilError(t, err)
	root = filepath.ToSlash(root)
	for _, dir := range []string{"src", "packages/c/src", ".yarn/cache"} {
		assert.NilError(t, os.MkdirAll(filepath.Join(root, dir), 0o755))
	}
	archive := root + "/.yarn/cache/dep-npm-1.0.0-0123456789-abcdef.zip"
	writeZip(t, archive, map[string]string{"node_modules/dep/index.d.ts": "export declare const dep: number;\n"})

	fs := pnpvfs.From(osvfs.FS())
	wm := NewWatchManager(io.Discard, fs.DirectoryExists, fs.CaseSensitivity())
	wm.Pnp = true
	backend := &statWatchBackend{}
	wm.SetBackend(backend)
	archiveDir := tspath.RootedDirectoryPathFromAbsolute(archive + "/node_modules/dep")
	assert.Assert(t, fs.DirectoryExists(archiveDir), "pnpvfs serves the archive contents as a directory")

	desired := map[tspath.RootedDirectoryPath]bool{
		archiveDir: false,
		tspath.RootedDirectoryPathFromAbsolute(root + "/.yarn/__virtual__/c-virtual-0123/1/packages/c/src"): false,
		tspath.RootedDirectoryPathFromAbsolute(root + "/src"):                                               true,
	}
	assert.NilError(t, wm.ReconcileWatches(wm.ResolveDesiredDirs(desired)))

	slices.Sort(backend.watched)
	assert.DeepEqual(t, backend.watched, []string{root + "/packages/c/src", root + "/src"})
}

func writeZip(t *testing.T, path string, files map[string]string) {
	t.Helper()
	f, err := os.Create(path)
	assert.NilError(t, err)
	w := zip.NewWriter(f)
	for name, content := range files {
		entry, err := w.Create(name)
		assert.NilError(t, err)
		_, err = entry.Write([]byte(content))
		assert.NilError(t, err)
	}
	assert.NilError(t, w.Close())
	assert.NilError(t, f.Close())
}
