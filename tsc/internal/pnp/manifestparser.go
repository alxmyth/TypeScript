package pnp

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/microsoft/TypeScript/tsc/internal/json"

	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/vfs"
)

var manifestRegex = regexp.MustCompile(`(const[ \r\n]+RAW_RUNTIME_STATE[ \r\n]*=[ \r\n]*|hydrateRuntimeState\(JSON\.parse\()'`)

type LinkType string

const (
	LinkTypeSoft LinkType = "SOFT"
	LinkTypeHard LinkType = "HARD"
)

type PackageDependency struct {
	Ident     string
	Reference string // Either the direct reference or alias reference
	AliasName string // Empty if not an alias
}

func (pd PackageDependency) IsAlias() bool {
	return pd.AliasName != ""
}

func (pd PackageDependency) Locator() Locator {
	name := pd.Ident
	if pd.IsAlias() {
		name = pd.AliasName
	}
	return Locator{Name: name, Reference: pd.Reference}
}

type PackageInfo struct {
	PackageLocation     string              `json:"packageLocation"`
	PackageDependencies []PackageDependency `json:"packageDependencies,omitempty"`
	LinkType            LinkType            `json:"linkType,omitempty"`
	DiscardFromLookup   bool                `json:"discardFromLookup,omitempty"`
	PackagePeers        []string            `json:"packagePeers,omitempty"`
}

type Locator struct {
	Name      string `json:"name"`
	Reference string `json:"reference"`
}

// packageLocator is the package that owns the paths below a package location.
type packageLocator struct {
	locator           Locator
	discardFromLookup bool
}

type PnpManifestData struct {
	dirPath string
	// realDirPath is the real path of dirPath when the two differ: the project was reached
	// through a symlink, or .pnp.cjs is itself one, as in a symlink forest such as Bazel's
	// runfiles. Node loads .pnp.cjs by its real path, so Yarn resolves package locations
	// against this directory.
	realDirPath string

	ignorePatternData      *regexp.Regexp
	enableTopLevelFallback bool

	fallbackPool       map[string]*PackageDependency
	fallbackExclusions map[Locator]struct{}

	dependencyTreeRootSet map[Locator]struct{}

	packageRegistry map[Locator]*PackageInfo
	// packageLocators maps each package location, written as in the manifest ("./path/")
	// and keyed by locationKey, to the package that owns the paths below it.
	packageLocators map[string]*packageLocator

	// caseInsensitive is set when the manifest comes from a case-insensitive file system.
	// Locations that differ only in case name one directory there, so packageLocators keys
	// them folded like tspath.ToFileNameLowerCase.
	caseInsensitive bool
}

func (data *PnpManifestData) caseSensitivity() tspath.CaseSensitivity {
	if data.caseInsensitive {
		return tspath.CaseInsensitive
	}
	return tspath.CaseSensitive
}

// locationKey returns the key of packageLocators for a package location written as in the
// manifest: the location itself, or folded on a case-insensitive file system.
func (data *PnpManifestData) locationKey(location string) string {
	if data.caseInsensitive {
		return tspath.ToFileNameLowerCase(location)
	}
	return location
}

// locationBase returns the directory that package locations are relative to.
func (data *PnpManifestData) locationBase() string {
	if data.realDirPath != "" {
		return data.realDirPath
	}
	return data.dirPath
}

func parseManifestFromPath(fs vfs.FS, manifestDir string) (*PnpManifestData, error) {
	pnpDataString := ""

	data, ok := fs.ReadFile(tspath.RootedFilePathFromAbsolute(tspath.CombinePaths(manifestDir, ".pnp.data.json")))
	if ok {
		pnpDataString = data
	} else {
		dataString, err := extractPnpDataStringFromPath(fs, tspath.CombinePaths(manifestDir, ".pnp.cjs"))
		if err != nil {
			return nil, err
		}
		pnpDataString = dataString
	}

	manifest, err := parseManifestFromData(pnpDataString, manifestDir, fs.CaseSensitivity())
	if err != nil {
		return nil, err
	}
	pnpPath := tspath.CombinePaths(manifestDir, ".pnp.cjs")
	if realPath := fs.Realpath(tspath.RootedPathFromAbsolute(pnpPath)).AsString(); realPath != pnpPath {
		manifest.realDirPath = tspath.GetDirectoryPath(realPath)
	}
	return manifest, nil
}

func extractPnpDataStringFromPath(fs vfs.FS, path string) (string, error) {
	pnpScriptString, ok := fs.ReadFile(tspath.RootedFilePathFromAbsolute(path))
	if !ok {
		return "", errors.New("failed to read file: " + path)
	}
	loc := manifestRegex.FindStringIndex(pnpScriptString)
	if loc == nil {
		return "", errors.New("we failed to locate the PnP data payload inside its manifest file. Did you manually edit the file?")
	}

	start := loc[1]
	var b strings.Builder
	b.Grow(len(pnpScriptString))
	for i := start; i < len(pnpScriptString); i++ {
		if pnpScriptString[i] == '\'' {
			break
		}

		if pnpScriptString[i] != '\\' {
			b.WriteByte(pnpScriptString[i])
		}
	}
	return b.String(), nil
}

// parseManifestFromData parses the manifest of the project at manifestDir, on a file system
// with the given case sensitivity.
func parseManifestFromData(pnpDataString string, manifestDir string, caseSensitivity tspath.CaseSensitivity) (*PnpManifestData, error) {
	var rawData map[string]any
	if err := json.Unmarshal([]byte(pnpDataString), &rawData); err != nil {
		return nil, fmt.Errorf("failed to parse JSON PnP data: %w", err)
	}

	pnpData, err := parsePnpManifest(rawData, manifestDir, caseSensitivity)
	if err != nil {
		return nil, fmt.Errorf("failed to parse PnP data: %w", err)
	}

	return pnpData, nil
}

// TODO add error handling for corrupted data
func parsePnpManifest(rawData map[string]any, manifestDir string, caseSensitivity tspath.CaseSensitivity) (*PnpManifestData, error) {
	data := &PnpManifestData{
		dirPath:               manifestDir,
		fallbackPool:          make(map[string]*PackageDependency),
		fallbackExclusions:    make(map[Locator]struct{}),
		dependencyTreeRootSet: make(map[Locator]struct{}),
		packageRegistry:       make(map[Locator]*PackageInfo),
		packageLocators:       make(map[string]*packageLocator),
		caseInsensitive:       caseSensitivity.IsCaseInsensitive(),
	}

	if roots, ok := rawData["dependencyTreeRoots"].([]any); ok {
		for _, root := range roots {
			if rootMap, ok := root.(map[string]any); ok {
				data.dependencyTreeRootSet[Locator{
					Name:      getField(rootMap, "name", parseString),
					Reference: getField(rootMap, "reference", parseString),
				}] = struct{}{}
			}
		}
	}

	ignorePatternData := getField(rawData, "ignorePatternData", parseString)
	if ignorePatternData != "" {
		ignorePatternDataRegexp, err := regexp.Compile(ignorePatternData)
		// Skipping ignorePatternData if the regex is invalid, which can happen if the regex is not go-compatible
		if err == nil {
			data.ignorePatternData = ignorePatternDataRegexp
		}
	}

	data.enableTopLevelFallback = getField(rawData, "enableTopLevelFallback", parseBool)

	for _, dependency := range getField(rawData, "fallbackPool", parsePackageDependencies) {
		data.fallbackPool[dependency.Ident] = &dependency
	}

	if exclusions, ok := rawData["fallbackExclusionList"].([]any); ok {
		for _, exclusion := range exclusions {
			if exclusionArr, ok := exclusion.([]any); ok && len(exclusionArr) == 2 {
				name := parseString(exclusionArr[0])
				for _, reference := range parseStringArray(exclusionArr[1]) {
					data.fallbackExclusions[Locator{Name: name, Reference: reference}] = struct{}{}
				}
			}
		}
	}

	if registryData, ok := rawData["packageRegistryData"].([]any); ok {
		for _, entry := range registryData {
			if entryArr, ok := entry.([]any); ok && len(entryArr) == 2 {
				ident := parseString(entryArr[0])

				if versions, ok := entryArr[1].([]any); ok {
					for _, version := range versions {
						if versionArr, ok := version.([]any); ok && len(versionArr) == 2 {
							reference := parseString(versionArr[0])

							if infoMap, ok := versionArr[1].(map[string]any); ok {
								packageInfo := &PackageInfo{
									PackageLocation:     getField(infoMap, "packageLocation", parseString),
									PackageDependencies: getField(infoMap, "packageDependencies", parsePackageDependencies),
									LinkType:            LinkType(getField(infoMap, "linkType", parseString)),
									DiscardFromLookup:   getField(infoMap, "discardFromLookup", parseBool),
									PackagePeers:        getField(infoMap, "packagePeers", parseStringArray),
								}

								data.addPackage(Locator{Name: ident, Reference: reference}, packageInfo)
							}
						}
					}
				}
			}
		}
	}

	return data, nil
}

// addPackage registers a package, and its location the way Yarn does: a location belongs to
// its first package unless a later one is not discarded from lookups, and it is discarded
// from lookups only if all its packages are.
func (data *PnpManifestData) addPackage(locator Locator, info *PackageInfo) {
	data.packageRegistry[locator] = info
	location := data.locationKey(info.PackageLocation)
	entry := data.packageLocators[location]
	if entry == nil {
		data.packageLocators[location] = &packageLocator{locator: locator, discardFromLookup: info.DiscardFromLookup}
		return
	}
	entry.discardFromLookup = entry.discardFromLookup && info.DiscardFromLookup
	if !info.DiscardFromLookup {
		entry.locator = locator
	}
}

// Helper functions for parsing JSON values - following patterns from tsoptions.parseString, etc.
func parseString(value any) string {
	if str, ok := value.(string); ok {
		return str
	}
	return ""
}

func parseBool(value any) bool {
	if val, ok := value.(bool); ok {
		return val
	}
	return false
}

func parseStringArray(value any) []string {
	if arr, ok := value.([]any); ok {
		if arr == nil {
			return nil
		}
		result := make([]string, 0, len(arr))
		for _, v := range arr {
			if str, ok := v.(string); ok {
				result = append(result, str)
			}
		}
		return result
	}
	return nil
}

func parsePackageDependencies(value any) []PackageDependency {
	var result []PackageDependency
	if arr, ok := value.([]any); ok {
		for _, item := range arr {
			if pair, ok := item.([]any); ok && len(pair) == 2 {
				ident := parseString(pair[0])

				// Check if second element is string (simple reference) or array (alias)
				if str, ok := pair[1].(string); ok {
					result = append(result, PackageDependency{
						Ident:     ident,
						Reference: str,
						AliasName: "",
					})
				} else if aliasPair, ok := pair[1].([]any); ok && len(aliasPair) == 2 {
					result = append(result, PackageDependency{
						Ident:     ident,
						Reference: parseString(aliasPair[1]),
						AliasName: parseString(aliasPair[0]),
					})
				}
			}
		}
	}
	return result
}

func getField[T any](m map[string]any, key string, parser func(any) T) T {
	if val, exists := m[key]; exists {
		return parser(val)
	}
	var zero T
	return zero
}
