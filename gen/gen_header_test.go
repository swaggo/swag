package gen

import (
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// conventionalHeader is the regular expression the go:generate documentation
// says a generated Go source file should contain a line matching, so that both
// humans and machine tools can tell the file was produced mechanically.
//
// https://pkg.go.dev/cmd/go#hdr-Generate_Go_files_by_processing_source
var conventionalHeader = regexp.MustCompile(`(?m)^// Code generated .* DO NOT EDIT\.$`)

// generateDocs drives the very same entry point `swag init` uses
// (cmd/swag/main.go calls gen.New().Build) and hands back the docs.go that was
// written to disk. Nothing about the header is assembled by the test: it is
// whatever packageTemplate renders and formatSource leaves behind.
func generateDocs(t *testing.T, generatedTime bool) string {
	t.Helper()

	outputDir := filepath.Join(t.TempDir(), "docs")

	config := &Config{
		SearchDir:     searchDir,
		MainAPIFile:   "./main.go",
		OutputDir:     outputDir,
		OutputTypes:   []string{"go"},
		PackageName:   "docs",
		GeneratedTime: generatedTime,
		Debugger:      log.New(io.Discard, "", 0),
	}

	require.NoError(t, New().Build(config))

	code, err := os.ReadFile(filepath.Join(outputDir, "docs.go"))
	require.NoError(t, err)

	return string(code)
}

func firstLine(code string) string {
	if idx := strings.IndexByte(code, '\n'); idx >= 0 {
		return code[:idx]
	}

	return code
}

// The reported bug: `swag init` (default flags) emits a header that the Go tool
// does not recognise as marking generated code.
func TestGeneratedFileHeader_DefaultMatchesConventionalHeader(t *testing.T) {
	code := generateDocs(t, false)

	assert.Truef(t, conventionalHeader.MatchString(code),
		"generated docs.go has no line matching the go:generate convention %q; first line was %q",
		conventionalHeader.String(), firstLine(code))
}

// Same report, but with --generatedTime, which renders a different header line
// through the same template.
func TestGeneratedFileHeader_GeneratedTimeMatchesConventionalHeader(t *testing.T) {
	code := generateDocs(t, true)

	assert.Truef(t, conventionalHeader.MatchString(code),
		"generated docs.go has no line matching the go:generate convention %q; first line was %q",
		conventionalHeader.String(), firstLine(code))
}

// A header fix must keep producing a file the Go toolchain actually accepts.
func TestGeneratedFileHeader_KeepsCompilableGo(t *testing.T) {
	outputDir := filepath.Join(t.TempDir(), "docs")

	config := &Config{
		SearchDir:   searchDir,
		MainAPIFile: "./main.go",
		OutputDir:   outputDir,
		OutputTypes: []string{"go"},
		PackageName: "docs",
		Debugger:    log.New(io.Discard, "", 0),
	}

	require.NoError(t, New().Build(config))

	goCMD, err := exec.LookPath("go")
	require.NoError(t, err)

	cmd := exec.Command(goCMD, "build", filepath.Join(outputDir, "docs.go"))

	out, err := cmd.CombinedOutput()
	require.NoErrorf(t, err, "generated docs.go does not compile: %s", out)
}

// A header fix must not touch the generated registration/variable body that
// callers rely on at runtime.
func TestGeneratedFileHeader_KeepsGeneratedBody(t *testing.T) {
	code := generateDocs(t, false)

	assert.Contains(t, code, "package docs")
	assert.Contains(t, code, "var SwaggerInfo = &swag.Spec{")
	assert.Contains(t, code, "swag.Register(SwaggerInfo.InstanceName(), SwaggerInfo)")
	assert.Contains(t, code, "SwaggerTemplate")
	assert.Contains(t, code, "docTemplate")
}

// A header fix must keep naming the tool that produced the file.
func TestGeneratedFileHeader_KeepsGeneratorAttribution(t *testing.T) {
	code := generateDocs(t, false)

	assert.Contains(t, code, "swaggo/swag")
}
