package compiler

import (
	"strings"
	"testing"

	"github.com/microsoft/TypeScript/tsc/internal/diagnostics"
	"github.com/microsoft/TypeScript/tsc/internal/pnp"
	"github.com/microsoft/TypeScript/tsc/internal/tsoptions"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
	"github.com/microsoft/TypeScript/tsc/internal/vfs/vfstest"
	"gotest.tools/v3/assert"
)

func TestUnusablePnpManifestIsReported(t *testing.T) {
	t.Parallel()
	fs := vfstest.FromMap(map[string]any{
		// A loader that does not inline its data, without the .pnp.data.json it then needs.
		"/repo/.pnp.cjs":      "module.exports = {};\n",
		"/repo/tsconfig.json": `{"compilerOptions":{"noLib":true,"module":"nodenext"},"files":["a.ts","b.ts"]}`,
		"/repo/a.ts":          `import { value } from "dep"; export const a = value;`,
		"/repo/b.ts":          `import { other } from "other"; export const b = other;`,
	}, tspath.CaseSensitive)
	pnpApi := pnp.InitPnpApi(fs, "/repo")
	config, configDiagnostics := tsoptions.GetParsedCommandLineOfConfigFile("/repo/tsconfig.json", nil, nil, tsoptions.NewDefaultParseConfigHost(fs, pnpApi), nil)
	assert.Equal(t, len(configDiagnostics), 0)
	program, err := NewProgram(t.Context(), ProgramOptions{Config: config, Host: NewCompilerHost(fs, "/", nil, pnpApi, nil, nil)})
	assert.NilError(t, err)

	var reported []string
	for _, d := range program.GetProgramDiagnostics() {
		if d.Code() == diagnostics.The_Yarn_PnP_manifest_0_cannot_be_used_Colon_1.Code() {
			reported = append(reported, d.String())
		}
	}
	// Reported once for the program, however many imports it fails.
	assert.Equal(t, len(reported), 1, "%v", reported)
	assert.Assert(t, strings.Contains(reported[0], "/repo/.pnp.cjs"), reported[0])
	assert.Assert(t, strings.Contains(reported[0], "failed to locate the PnP data payload"), reported[0])
}
