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
	"strings"

	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/diagnostics"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/vfs"
)

type PnpApi struct {
	fs       vfs.FS
	url      string
	manifest *PnpManifestData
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
	if p.manifest == nil {
		return ""
	}
	return tspath.CombinePaths(p.manifest.dirPath, ".pnp.cjs")
}

func (p *PnpApi) RefreshManifest() (*PnpApi, error) {
	var newData *PnpManifestData
	var err error

	if p.manifest == nil {
		newData, err = p.findClosestPnpManifest()
	} else {
		newData, err = parseManifestFromPath(p.fs, p.manifest.dirPath)
	}

	if err != nil {
		return nil, err
	}

	p.manifest = newData
	return &PnpApi{fs: p.fs, url: p.url, manifest: newData}, nil
}

type PnpError struct {
	Message *diagnostics.Message
	Args    []any
}

func (p *PnpApi) ResolveToUnqualified(specifier string, parentPath string) (string, *PnpError) {
	if p.manifest == nil {
		panic("ResolveToUnqualified called with no PnP manifest available")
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

func (p *PnpApi) findClosestPnpManifest() (*PnpManifestData, error) {
	directoryPath := tspath.GetNormalizedAbsolutePath(p.url, tspath.RootedDirectoryPathFromNormalized("/"))

	for {
		pnpPath := tspath.CombinePaths(directoryPath, ".pnp.cjs")
		if p.fs.FileExists(tspath.RootedFilePathFromAbsolute(pnpPath)) {
			return parseManifestFromPath(p.fs, directoryPath)
		}

		if tspath.GetRootLength(directoryPath) == len(directoryPath) {
			return nil, errors.New("no PnP manifest found")
		}

		directoryPath = tspath.GetDirectoryPath(directoryPath)
	}
}

func (p *PnpApi) GetPackage(locator *Locator) *PackageInfo {
	packageInfo, ok := p.manifest.packageRegistry[*locator]
	if !ok {
		panic(locator.Name + " should have an entry in the package registry")
	}

	return packageInfo
}

// IsPathIgnored reports whether path is covered by the manifest's
// ignorePatternData, i.e. it is not managed by PnP and should resolve through the
// classic algorithm.
func (p *PnpApi) IsPathIgnored(path string) bool {
	if p.manifest == nil || p.manifest.ignorePatternData == nil || path == "" {
		return false
	}
	relativePath, ok := p.manifest.relativePath(path)
	return ok && p.manifest.isRelativePathIgnored(relativePath)
}

// IsPathManaged reports whether modules imported from path resolve through PnP. Paths
// covered by ignorePatternData, and paths outside the project that no package owns,
// resolve through the classic node_modules algorithm instead.
func (p *PnpApi) IsPathManaged(path string) bool {
	return p.FindLocator(path) != nil
}

// FindLocator returns the package that owns path, or nil when no package of the manifest
// owns it: the path is covered by ignorePatternData, lies outside the project and outside
// every package location, or is not absolute, such as the name of an editor's untitled
// buffer or of a synthetic file.
func (p *PnpApi) FindLocator(parentPath string) *Locator {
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
	if p.manifest == nil {
		return nil
	}

	currentPackage := p.FindLocator(currentDirectory.AsString())
	if currentPackage == nil {
		return nil
	}

	var typeRoots []tspath.RootedDirectoryPath
	for _, dep := range p.GetPackage(currentPackage).PackageDependencies {
		if strings.HasPrefix(dep.Ident, "@types/") && dep.Reference != "" {
			dependencyLocator := dep.Locator()
			packageInfo := p.GetPackage(&dependencyLocator)
			typeRoots = append(typeRoots, tspath.RootedDirectoryPathFromAbsolute(tspath.GetDirectoryPath(
				p.manifest.packagePath(packageInfo.PackageLocation, ""),
			)))
		}
	}

	return typeRoots
}

func (p *PnpApi) IsImportable(fromFileName string, toFileName string) bool {
	fromLocator := p.FindLocator(fromFileName)
	toLocator := p.FindLocator(toFileName)

	if fromLocator == nil || toLocator == nil {
		return false
	}

	fromInfo := p.GetPackage(fromLocator)
	for _, dep := range fromInfo.PackageDependencies {
		if dep.Reference == toLocator.Reference {
			if dep.IsAlias() && dep.AliasName == toLocator.Name {
				return true
			}

			if dep.Ident == toLocator.Name {
				return true
			}
		}
	}

	return false
}

func (p *PnpApi) GetPackageLocationAbsolutePath(packageInfo *PackageInfo) string {
	if packageInfo == nil {
		return ""
	}

	return p.manifest.packagePath(packageInfo.PackageLocation, "")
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
	pnpTypes := p.GetPnpTypeRoots(compilerOptions.GetBaseDirFromOptions(currentDirectory))

	if len(nmTypes) > 0 {
		return append(nmTypes, pnpTypes...), nmFromConfig
	}

	if len(pnpTypes) > 0 {
		return pnpTypes, false
	}

	return nil, false
}
