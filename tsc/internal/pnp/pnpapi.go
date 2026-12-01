package pnp

/*
 * Yarn Plug'n'Play (generally referred to as Yarn PnP) is the default installation strategy in modern releases of Yarn.
 * Yarn PnP generates a single Node.js loader file in place of the typical node_modules folder.
 * This loader file, named .pnp.cjs, contains all information about your project's dependency tree, informing your tools as to
 * the location of the packages on the disk and letting them know how to resolve require and import calls.
 *
 * The full specification is available at https://yarnpkg.com/advanced/pnp-spec
 */
import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/diagnostics"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/vfs"
)

type PnpApi struct {
	fs  vfs.FS
	url string
	// dirPath is the folder of the .pnp.cjs that InitPnpApi found.
	dirPath string

	// The manifest is read when a path first needs it, and never again: RefreshManifest
	// returns a new API instead. err is why the manifest cannot be used, if it cannot.
	once     sync.Once
	manifest *PnpManifestData
	err      error
	// read is set once the manifest has been read without error.
	read atomic.Bool
}

// data reads the manifest, the first time only, and returns it, or nil if it cannot be used.
func (p *PnpApi) data() *PnpManifestData {
	p.once.Do(func() {
		p.manifest, p.err = parseManifestFromPath(p.fs, p.dirPath)
		p.read.Store(p.err == nil)
	})
	return p.manifest
}

func isNodeJSBuiltin(name string) bool {
	return core.NodeCoreModules()[name]
}

func isDependencyTreeRoot(m *PnpManifestData, loc *Locator) bool {
	_, ok := m.dependencyTreeRootSet[*loc]
	return ok
}

func findDependency(dependencies []PackageDependency, ident string) *PackageDependency {
	for i := range dependencies {
		if dependencies[i].Ident == ident {
			return &dependencies[i]
		}
	}
	return nil
}

func viaSuffix(specifier string, ident string) string {
	if ident != specifier {
		return ident + " (via \"" + specifier + "\")"
	}
	return ""
}

// TODO: implement this from yarn sourcecode
// https://github.com/yarnpkg/berry/blob/master/packages/yarnpkg-pnp/sources/loader/makeApi.ts#L458
func findBrokenPeerDependencies(specifier string, parent *Locator) []Locator {
	return []Locator{}
}

func (p *PnpApi) GetManifestPath() string {
	return tspath.CombinePaths(p.dirPath, ".pnp.cjs")
}

// ManifestError reads the manifest, if no path has needed it yet, and returns why it cannot
// be used, or nil if it can. Resolution reports such a manifest when a path first needs it.
func (p *PnpApi) ManifestError() error {
	if p.data() == nil {
		return fmt.Errorf("the Yarn PnP manifest %s cannot be used: %w", p.GetManifestPath(), p.err)
	}
	return nil
}

// RefreshManifest returns a new API that looks for the manifest again. It leaves p unchanged,
// as requests may still be using it. A manifest that is gone is an error, not the end of PnP:
// an install deletes and rewrites it, and the caller keeps p until it is back. When p has read a
// manifest that can be used, it reads the new one at once, and returns an error instead of an
// API if that one cannot be used: an install that fails, or is still writing .pnp.cjs and
// .pnp.data.json, leaves such a manifest, and the caller keeps p until a later change makes
// the manifest usable again. Otherwise the new API reads its manifest when a path first
// needs it, as a new API does.
func (p *PnpApi) RefreshManifest() (*PnpApi, error) {
	next := InitPnpApi(p.fs, p.url)
	if next == nil {
		return nil, fmt.Errorf("the Yarn PnP manifest %s no longer exists", p.GetManifestPath())
	}
	if p.read.Load() {
		if err := next.ManifestError(); err != nil {
			return nil, err
		}
	}
	return next, nil
}

type PnpError struct {
	Message *diagnostics.Message
	Args    []any
}

func (p *PnpApi) ResolveToUnqualified(specifier string, parentPath string) (string, *PnpError) {
	if p.data() == nil {
		return "", manifestError(p.dirPath, p.err.Error())
	}

	ident, modulePath, err := p.ParseBareIdentifier(specifier)
	if err != nil {
		// Skipping resolution
		return "", err
	}

	parentLocator := p.FindLocator(parentPath)
	if parentLocator == nil {
		// The parent is not managed by PnP; Yarn hands such requests to Node's own resolution.
		return "", nil
	}

	parentPkg := p.GetPackage(parentLocator)
	referenceOrAlias := findDependency(parentPkg.PackageDependencies, ident)

	// If not found, try fallback if enabled. Like Yarn, the top-level package and the packages
	// excluded from the fallbacks do not use them.
	if referenceOrAlias == nil && p.manifest.enableTopLevelFallback && parentLocator.Name != "" {
		if _, excluded := p.manifest.fallbackExclusions[*parentLocator]; !excluded {
			referenceOrAlias = p.ResolveViaFallback(ident)
		}
	}

	if referenceOrAlias == nil {
		if isNodeJSBuiltin(specifier) {
			if isDependencyTreeRoot(p.manifest, parentLocator) {
				return "", &PnpError{Message: diagnostics.Your_application_tried_to_access_0_While_this_module_is_usually_interpreted_as_a_Node_builtin_your_resolver_is_running_inside_a_non_Node_resolution_context_where_such_builtins_are_ignored_Since_0_isn_t_otherwise_declared_in_your_dependencies_this_makes_the_require_call_ambiguous_and_unsound_Required_package_Colon_0_1_Required_by_Colon_2, Args: []any{ident, ident, viaSuffix(specifier, ident), parentPath}}
			}
			return "", &PnpError{Message: diagnostics.X_0_tried_to_access_1_While_this_module_is_usually_interpreted_as_a_Node_builtin_your_resolver_is_running_inside_a_non_Node_resolution_context_where_such_builtins_are_ignored_Since_1_isn_t_otherwise_declared_in_0_s_dependencies_this_makes_the_require_call_ambiguous_and_unsound_Required_package_Colon_1_2_Required_by_Colon_3, Args: []any{parentLocator.Name, ident, ident, parentLocator.Name, ident, viaSuffix(specifier, ident), parentPath}}
		}

		if isDependencyTreeRoot(p.manifest, parentLocator) {
			return "", &PnpError{Message: diagnostics.Your_application_tried_to_access_0_but_it_isn_t_declared_in_your_dependencies_this_makes_the_require_call_ambiguous_and_unsound_Required_package_Colon_0_1_Required_by_Colon_2, Args: []any{ident, ident, viaSuffix(specifier, ident), parentPath}}
		}

		brokenAncestors := findBrokenPeerDependencies(specifier, parentLocator)
		allBrokenAreRoots := len(brokenAncestors) > 0
		if allBrokenAreRoots {
			for _, brokenAncestor := range brokenAncestors {
				if !isDependencyTreeRoot(p.manifest, &brokenAncestor) {
					allBrokenAreRoots = false
					break
				}
			}
		}

		if len(brokenAncestors) > 0 && allBrokenAreRoots {
			return "", &PnpError{Message: diagnostics.Your_application_tried_to_access_0_a_peer_dependency_this_isn_t_allowed_as_there_is_no_ancestor_to_satisfy_the_requirement_Use_a_devDependency_if_needed_Required_package_Colon_0_Required_by_Colon_1, Args: []any{ident, ident, parentPath}}
		} else {
			return "", &PnpError{Message: diagnostics.X_0_tried_to_access_1_a_peer_dependency_but_it_isn_t_provided_by_its_ancestors_Slashyour_application_this_makes_the_require_call_ambiguous_and_unsound_Required_package_Colon_1_Required_by_Colon_2, Args: []any{parentLocator.Name, ident, ident, parentPath}}
		}
	}

	dependencyLocator := referenceOrAlias.Locator()
	dependencyPkg := p.GetPackage(&dependencyLocator)
	return p.manifest.packagePath(dependencyPkg.PackageLocation, modulePath), nil
}

// packagePath returns the path of modulePath, "" or "/sub/path" as ParseBareIdentifier
// returns it, inside the package at packageLocation, normalized and without a trailing
// separator.
func (m *PnpManifestData) packagePath(packageLocation string, modulePath string) string {
	// Keep modulePath relative to the package location rather than letting ResolvePath
	// treat it as an absolute path.
	return tspath.ResolvePathWithoutTrailingDirectorySeparator(m.locationBase(), packageLocation, "."+modulePath)
}

func (p *PnpApi) findClosestPnpManifest() (string, error) {
	directoryPath := tspath.GetNormalizedAbsolutePath(p.url, tspath.RootedDirectoryPathFromNormalized("/"))

	for {
		pnpPath := tspath.CombinePaths(directoryPath, ".pnp.cjs")
		if p.fs.FileExists(tspath.RootedFilePathFromAbsolute(pnpPath)) {
			return directoryPath, nil
		}

		if tspath.GetRootLength(directoryPath) == len(directoryPath) {
			return "", errors.New("no PnP manifest found")
		}

		directoryPath = tspath.GetDirectoryPath(directoryPath)
	}
}

func (p *PnpApi) GetPackage(locator *Locator) *PackageInfo {
	packageInfo, ok := p.data().packageRegistry[*locator]
	if !ok {
		panic(locator.Name + " should have an entry in the package registry")
	}

	return packageInfo
}

// IsPathManaged reports whether modules imported from path resolve through PnP. Paths
// covered by ignorePatternData, and paths outside the project that no package owns,
// resolve through the classic node_modules algorithm instead.
//
// A manifest that cannot be used manages every path: resolution then reports why, rather
// than looking for node_modules folders that a Yarn project does not have.
func (p *PnpApi) IsPathManaged(path string) bool {
	return p.data() == nil || p.FindLocator(path) != nil
}

// FindLocator returns the package that owns path, or nil when no package of the manifest
// owns it: the path is covered by ignorePatternData, lies outside the project and outside
// every package location, or is not absolute, such as the name of an editor's untitled
// buffer or of a synthetic file. It also returns nil when the manifest cannot be used.
func (p *PnpApi) FindLocator(parentPath string) *Locator {
	if p.data() == nil {
		return nil
	}
	relativePath, ok := p.manifest.relativePath(parentPath)
	if !ok || tspath.IsRootedDiskPath(relativePath) || p.manifest.isRelativePathIgnored(relativePath) {
		return nil
	}

	// Like Yarn, look the path up among the package locations, written "./path/" or
	// "../path/", and then each of its parent directories. On a case-insensitive file
	// system, where the locations are folded, look its folded form up.
	location := relativePath
	if !isOutsideProject(relativePath) {
		location = "./" + relativePath
	}
	location = p.manifest.locationKey(tspath.EnsureTrailingDirectorySeparator(location))
	for {
		if entry := p.manifest.packageLocators[location]; entry != nil && !entry.discardFromLookup {
			return &entry.locator
		}
		parent := strings.LastIndexByte(location[:len(location)-1], '/')
		if parent < 0 {
			return nil
		}
		location = location[:parent+1]
	}
}

// relativePath returns path relative to the project directory, or false for a path that is
// not absolute, which names no file of the project. On a case-insensitive file system, path
// can be in other letter case than the manifest and the disk use, such as a working
// directory typed that way, which os.Getwd keeps, and still name a file of the project.
//
// A project found through a symlink has two directories: the manifest directory as found
// and its real path. Paths below either are relative to it, so that a file keeps its
// package once TypeScript follows the symlinks of its path. Other paths are relative to
// the real path, like the package locations outside the project.
func (m *PnpManifestData) relativePath(path string) (string, bool) {
	if tspath.GetRootLength(path) == 0 {
		return "", false
	}
	relative := tspath.GetRelativePathFromDirectory(m.dirPath, path, m.caseSensitivity())
	if m.realDirPath != "" && isOutsideProject(relative) {
		relative = tspath.GetRelativePathFromDirectory(m.realDirPath, path, m.caseSensitivity())
	}
	return relative, true
}

func isOutsideProject(relativePath string) bool {
	return relativePath == ".." || strings.HasPrefix(relativePath, "../") || tspath.IsRootedDiskPath(relativePath)
}

// isRelativePathIgnored reports whether ignorePatternData covers the path, relative to the
// project. Like Yarn, it never covers paths outside the project.
func (m *PnpManifestData) isRelativePathIgnored(relativePath string) bool {
	return m.ignorePatternData != nil && !isOutsideProject(relativePath) && m.ignorePatternData.MatchString(relativePath)
}

func (p *PnpApi) ResolveViaFallback(name string) *PackageDependency {
	if p.data() == nil {
		return nil
	}

	topLevelPkg := p.manifest.packageRegistry[Locator{Name: "", Reference: ""}]

	if topLevelPkg != nil {
		if dep := findDependency(topLevelPkg.PackageDependencies, name); dep != nil {
			return dep
		}
	}

	return p.manifest.fallbackPool[name]
}

func (p *PnpApi) ParseBareIdentifier(specifier string) (ident string, modulePath string, err *PnpError) {
	if len(specifier) == 0 {
		return "", "", &PnpError{Message: diagnostics.Empty_specifier_Colon_0, Args: []any{specifier}}
	}

	firstSlash := strings.Index(specifier, "/")

	if specifier[0] == '@' {
		if firstSlash == -1 {
			return "", "", &PnpError{Message: diagnostics.Invalid_specifier_Colon_0, Args: []any{specifier}}
		}

		secondSlash := strings.Index(specifier[firstSlash+1:], "/")

		if secondSlash == -1 {
			ident = specifier
		} else {
			ident = specifier[:firstSlash+1+secondSlash]
		}
	} else {
		beforeFirstSlash, _, found := strings.Cut(specifier, "/")

		if !found {
			ident = specifier
		} else {
			ident = beforeFirstSlash
		}
	}

	modulePath = specifier[len(ident):]

	return ident, modulePath, nil
}

func (p *PnpApi) GetPnpTypeRoots(currentDirectory tspath.RootedDirectoryPath) []tspath.RootedDirectoryPath {
	return p.scopedTypeRoots(currentDirectory, "@types")
}

// scopedTypeRoots returns the folder of each scope/* dependency of the package that owns
// currentDirectory: the type roots that its node_modules/<scope> would be.
func (p *PnpApi) scopedTypeRoots(currentDirectory tspath.RootedDirectoryPath, scope string) []tspath.RootedDirectoryPath {
	if p.data() == nil {
		return nil
	}

	currentPackage := p.FindLocator(currentDirectory.AsString())
	if currentPackage == nil {
		return nil
	}

	var typeRoots []tspath.RootedDirectoryPath
	for _, dep := range p.GetPackage(currentPackage).PackageDependencies {
		if strings.HasPrefix(dep.Ident, scope+"/") && dep.Reference != "" {
			dependencyLocator := dep.Locator()
			packageInfo := p.GetPackage(&dependencyLocator)
			typeRoots = append(typeRoots, tspath.RootedDirectoryPathFromAbsolute(tspath.GetDirectoryPath(
				p.manifest.packagePath(packageInfo.PackageLocation, ""),
			)))
		}
	}

	return typeRoots
}

// IsImportable reports whether the package that owns fromFileName declares a dependency on the
// package that owns toFileName, which editor features offer to import. Like the package.json
// filter of node_modules packages, it leaves out packages that only the fallbacks provide.
func (p *PnpApi) IsImportable(fromFileName string, toFileName string) bool {
	fromLocator := p.FindLocator(fromFileName)
	toLocator := p.FindLocator(toFileName)

	if fromLocator == nil || toLocator == nil {
		return false
	}

	return p.declaredDependencyName(p.GetPackage(fromLocator), toLocator) != ""
}

// GetDependencyName returns the name under which the package from imports the package to,
// both of which FindLocator returned: the name of the dependency it declares on to, or "" if
// it declares none. A dependency on a virtual instance of a workspace or portal also names
// the package at its own path, which the resolver uses for it (see
// DevirtualizeWorkspacePath). A cache package with peer dependencies is named only by the
// instance the dependency resolves to.
func (p *PnpApi) GetDependencyName(from *Locator, to *Locator) string {
	return p.declaredDependencyName(p.GetPackage(from), to)
}

// declaredDependencyName returns the name of the dependency that the package whose entry in
// the package registry is fromInfo declares on the package to, or "". A dependency on a
// virtual instance of a workspace or portal counts as a dependency on the package itself.
func (p *PnpApi) declaredDependencyName(fromInfo *PackageInfo, to *Locator) string {
	target := p.devirtualizeWorkspaceLocator(*to)
	for _, dependency := range fromInfo.PackageDependencies {
		if locator := dependency.Locator(); locator.Name == to.Name && p.devirtualizeWorkspaceLocator(locator) == target {
			return dependency.Ident
		}
	}
	return ""
}

// DevirtualizeWorkspacePath returns the path that path, a path inside a virtual instance of
// a workspace or portal, has in the package's own directory, and any other path unchanged.
// Yarn creates a virtual instance of a package for each set of peer dependencies its parents
// provide, at a path under .yarn/__virtual__ that maps to the package's directory. Loading a
// workspace or portal from its own path gives it one identity however it is reached, by name
// or through paths and project references, as the symlinks of the node_modules and pnpm
// linkers do. Cache packages keep their virtual paths, since their peer dependencies resolve
// only from there.
func (p *PnpApi) DevirtualizeWorkspacePath(path string) string {
	// Yarn requires virtual folders to be named __virtual__.
	if !strings.Contains(path, "/__virtual__/") {
		return path
	}
	locator := p.FindLocator(path)
	if locator == nil {
		return path
	}
	return p.devirtualizePackagePath(path, locator)
}

// devirtualizePackagePath returns the path that path, a path inside the package at locator, has
// in the workspace or portal that locator is a virtual instance of, and path itself for any
// other package. On a case-insensitive file system, path may spell the package's directory in
// another case than the manifest does.
func (p *PnpApi) devirtualizePackagePath(path string, locator *Locator) string {
	base := p.devirtualizeWorkspaceLocator(*locator)
	if base == *locator {
		return path
	}
	virtualDirectory := p.GetPackageLocationAbsolutePath(p.GetPackage(locator))
	subPath, ok := p.manifest.caseSensitivity().TrimPrefix(path, virtualDirectory)
	if !ok || subPath != "" && subPath[0] != '/' {
		return path
	}
	return p.GetPackageLocationAbsolutePath(p.GetPackage(&base)) + subPath
}

// devirtualizeWorkspaceLocator returns the workspace or portal that locator is a virtual
// instance of, and locator itself for any other package.
func (p *PnpApi) devirtualizeWorkspaceLocator(locator Locator) Locator {
	// Virtual references are "virtual:<hash>#<base reference>", and base references such as
	// patch: ones may contain "#" themselves.
	virtual, baseReference, ok := strings.Cut(locator.Reference, "#")
	if !ok || !strings.HasPrefix(virtual, "virtual:") {
		return locator
	}
	base := Locator{Name: locator.Name, Reference: baseReference}
	if !strings.HasPrefix(baseReference, "portal:") && !isDependencyTreeRoot(p.manifest, &base) {
		return locator
	}
	if _, ok := p.manifest.packageRegistry[base]; !ok {
		return locator
	}
	return base
}

func (p *PnpApi) GetPackageLocationAbsolutePath(packageInfo *PackageInfo) string {
	if packageInfo == nil {
		return ""
	}

	return p.data().packagePath(packageInfo.PackageLocation, "")
}

// GetDependencyNames returns the names under which the package that owns parentPath
// imports its dependencies, in manifest order, or nil when no package owns it. The
// package's entry for itself is left out, and so are peer dependencies that its parent does
// not provide.
func (p *PnpApi) GetDependencyNames(parentPath string) []string {
	locator := p.FindLocator(parentPath)
	if locator == nil {
		return nil
	}
	info := p.GetPackage(locator)
	names := make([]string, 0, len(info.PackageDependencies))
	for _, dependency := range info.PackageDependencies {
		if dependency.Locator() != *locator {
			names = append(names, dependency.Ident)
		}
	}
	return names
}

// Checks if toFileName is in a module defined in the dependencies of fromFileName
func (p *PnpApi) IsInPnpModule(toFileName string, fromFileName string) bool {
	fromLocator := p.FindLocator(fromFileName)
	toLocator := p.FindLocator(toFileName)

	if fromLocator != nil && toLocator != nil && fromLocator.Name != toLocator.Name {
		fromInfo := p.GetPackage(fromLocator)
		for _, dep := range fromInfo.PackageDependencies {
			if dep.Ident == toLocator.Name {
				return true
			}

			if dep.IsAlias() && dep.AliasName == toLocator.Name {
				return true
			}
		}
	}
	return false
}

func (p *PnpApi) AppendPnpTypeRoots(nmTypes []tspath.RootedDirectoryPath, currentDirectory tspath.RootedDirectoryPath, compilerOptions *core.CompilerOptions, nmFromConfig bool) ([]tspath.RootedDirectoryPath, bool) {
	// Explicit typeRoots replace the default ones, as they do with the node_modules linkers.
	// PnP creates no node_modules, so a configured node_modules/<scope> folder stands for the
	// <scope> dependencies of the package that owns the folder containing node_modules.
	if nmFromConfig {
		typeRoots := make([]tspath.RootedDirectoryPath, 0, len(nmTypes))
		for _, root := range nmTypes {
			typeRoots = append(typeRoots, root)
			scope, nodeModules := root.BaseName(), root.AsPath().Directory()
			if strings.HasPrefix(scope, "@") && nodeModules.BaseName() == "node_modules" {
				typeRoots = append(typeRoots, p.scopedTypeRoots(nodeModules.AsPath().Directory(), scope)...)
			}
		}
		return typeRoots, nmFromConfig
	}

	pnpTypes := p.GetPnpTypeRoots(compilerOptions.GetBaseDirFromOptions(currentDirectory))

	if len(nmTypes) > 0 {
		return append(nmTypes, pnpTypes...), nmFromConfig
	}

	if len(pnpTypes) > 0 {
		return pnpTypes, false
	}

	return nil, false
}
