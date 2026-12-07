package swag

import (
	"go/ast"
	goparser "go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPackagesDefinitions_ParseFile(t *testing.T) {
	pd := PackagesDefinitions{}
	packageDir := "github.com/swaggo/swag/testdata/simple"
	assert.NoError(t, pd.ParseFile(packageDir, "testdata/simple/main.go", nil, ParseAll))
	assert.Equal(t, 1, len(pd.packages))
	assert.Equal(t, 1, len(pd.files))
}

func TestPackagesDefinitions_collectAstFile(t *testing.T) {
	pd := PackagesDefinitions{}
	fileSet := token.NewFileSet()
	assert.NoError(t, pd.CollectAstFile(fileSet, "", "", nil, ParseAll))

	firstFile := &ast.File{
		Name: &ast.Ident{Name: "main.go"},
	}

	packageDir := "github.com/swaggo/swag/testdata/simple"
	assert.NoError(t, pd.CollectAstFile(fileSet, packageDir, "testdata/simple/"+firstFile.Name.String(), firstFile, ParseAll))
	assert.NotEmpty(t, pd.packages[packageDir])

	absPath, _ := filepath.Abs("testdata/simple/" + firstFile.Name.String())
	astFileInfo := &AstFileInfo{
		FileSet:     fileSet,
		File:        firstFile,
		Path:        absPath,
		PackagePath: packageDir,
		ParseFlag:   ParseAll,
	}
	assert.Equal(t, pd.files[firstFile], astFileInfo)

	// Override
	assert.NoError(t, pd.CollectAstFile(fileSet, packageDir, "testdata/simple/"+firstFile.Name.String(), firstFile, ParseAll))
	assert.Equal(t, pd.files[firstFile], astFileInfo)

	// Another file
	secondFile := &ast.File{
		Name: &ast.Ident{Name: "api.go"},
	}
	assert.NoError(t, pd.CollectAstFile(fileSet, packageDir, "testdata/simple/"+secondFile.Name.String(), secondFile, ParseAll))
}

func TestPackagesDefinitions_rangeFiles(t *testing.T) {
	pd := PackagesDefinitions{
		files: map[*ast.File]*AstFileInfo{
			{
				Name: &ast.Ident{Name: "main.go"},
			}: {
				File:        &ast.File{Name: &ast.Ident{Name: "main.go"}},
				Path:        "testdata/simple/main.go",
				PackagePath: "main",
			},
			{
				Name: &ast.Ident{Name: "api.go"},
			}: {
				File:        &ast.File{Name: &ast.Ident{Name: "api.go"}},
				Path:        "testdata/simple/api/api.go",
				PackagePath: "api",
			},
		},
	}

	i, expect := 0, []string{"testdata/simple/api/api.go", "testdata/simple/main.go"}
	_ = pd.RangeFiles(func(fileInfo *AstFileInfo) error {
		assert.Equal(t, expect[i], fileInfo.Path)
		i++
		return nil
	})
}

func TestPackagesDefinitions_ParseTypes(t *testing.T) {
	absPath, _ := filepath.Abs("")

	mainAST := ast.File{
		Name: &ast.Ident{Name: "main.go"},
		Decls: []ast.Decl{
			&ast.GenDecl{
				Tok: token.TYPE,
				Specs: []ast.Spec{
					&ast.TypeSpec{
						Name: &ast.Ident{Name: "Test"},
						Type: &ast.Ident{
							Name: "string",
						},
					},
				},
			},
		},
	}

	pd := PackagesDefinitions{
		files: map[*ast.File]*AstFileInfo{
			&mainAST: {
				File:        &mainAST,
				Path:        filepath.Join(absPath, "testdata/simple/main.go"),
				PackagePath: "main",
			},
			{
				Name: &ast.Ident{Name: "api.go"},
			}: {
				File:        &ast.File{Name: &ast.Ident{Name: "api.go"}},
				Path:        filepath.Join(absPath, "testdata/simple/api/api.go"),
				PackagePath: "api",
			},
		},
		packages: make(map[string]*PackageDefinitions),
	}

	_, err := pd.ParseTypes()
	assert.NoError(t, err)
}

func TestPackagesDefinitions_parseFunctionScopedTypesFromFile(t *testing.T) {
	mainAST := &ast.File{
		Name: &ast.Ident{Name: "main.go"},
		Decls: []ast.Decl{
			&ast.FuncDecl{
				Name: ast.NewIdent("TestFuncDecl"),
				Body: &ast.BlockStmt{
					List: []ast.Stmt{
						&ast.DeclStmt{
							Decl: &ast.GenDecl{
								Tok: token.TYPE,
								Specs: []ast.Spec{
									&ast.TypeSpec{
										Name: ast.NewIdent("response"),
										Type: ast.NewIdent("struct"),
									},
									&ast.TypeSpec{
										Name: ast.NewIdent("stringResponse"),
										Type: ast.NewIdent("string"),
									},
								},
							},
						},
					},
				},
			},
		},
	}

	pd := PackagesDefinitions{
		packages: make(map[string]*PackageDefinitions),
	}

	parsedSchema := make(map[*TypeSpecDef]*Schema)
	pd.parseFunctionScopedTypesFromFile(mainAST, "main", parsedSchema)

	assert.Len(t, parsedSchema, 1)

	_, ok := pd.uniqueDefinitions["main.go.TestFuncDecl.response"]
	assert.True(t, ok)

	_, ok = pd.packages["main"].TypeDefinitions["main.go.TestFuncDecl.response"]
	assert.True(t, ok)
}

func TestPackagesDefinitions_FindTypeSpec(t *testing.T) {
	userDef := TypeSpecDef{
		File: &ast.File{
			Name: &ast.Ident{Name: "user.go"},
		},
		TypeSpec: &ast.TypeSpec{
			Name: ast.NewIdent("User"),
		},
		PkgPath: "user",
	}
	var pkg = PackagesDefinitions{
		uniqueDefinitions: map[string]*TypeSpecDef{
			"user.Model": &userDef,
		},
	}

	var nilDef *TypeSpecDef
	assert.Equal(t, nilDef, pkg.FindTypeSpec("int", nil))
	assert.Equal(t, nilDef, pkg.FindTypeSpec("bool", nil))
	assert.Equal(t, nilDef, pkg.FindTypeSpec("string", nil))

	assert.Equal(t, &userDef, pkg.FindTypeSpec("user.Model", nil))
	assert.Equal(t, nilDef, pkg.FindTypeSpec("Model", nil))
}

func TestPackage_rangeFiles(t *testing.T) {
	pd := NewPackagesDefinitions()
	pd.files = map[*ast.File]*AstFileInfo{
		{
			Name: &ast.Ident{Name: "main.go"},
		}: {
			File:        &ast.File{Name: &ast.Ident{Name: "main.go"}},
			Path:        "testdata/simple/main.go",
			PackagePath: "main",
		},
		{
			Name: &ast.Ident{Name: "api.go"},
		}: {
			File:        &ast.File{Name: &ast.Ident{Name: "api.go"}},
			Path:        "testdata/simple/api/api.go",
			PackagePath: "api",
		},
		{
			Name: &ast.Ident{Name: "foo.go"},
		}: {
			File:        &ast.File{Name: &ast.Ident{Name: "foo.go"}},
			Path:        "vendor/foo/foo.go",
			PackagePath: "vendor/foo",
		},
		{
			Name: &ast.Ident{Name: "bar.go"},
		}: {
			File:        &ast.File{Name: &ast.Ident{Name: "bar.go"}},
			Path:        filepath.Join(runtime.GOROOT(), "bar.go"),
			PackagePath: "bar",
		},
	}

	var sorted []string
	processor := func(fileInfo *AstFileInfo) error {
		sorted = append(sorted, fileInfo.Path)
		return nil
	}
	assert.NoError(t, pd.RangeFiles(processor))
	assert.Equal(t, []string{"testdata/simple/api/api.go", "testdata/simple/main.go"}, sorted)

	assert.Error(t, pd.RangeFiles(func(fileInfo *AstFileInfo) error {
		return ErrFuncTypeField
	}))

}

func TestPackagesDefinitions_findTypeSpec(t *testing.T) {
	pd := PackagesDefinitions{}
	var nilTypeSpec *TypeSpecDef
	assert.Equal(t, nilTypeSpec, pd.findTypeSpec("model", "User"))

	userTypeSpec := TypeSpecDef{
		File:     &ast.File{},
		TypeSpec: &ast.TypeSpec{},
		PkgPath:  "model",
	}
	pd = PackagesDefinitions{
		packages: map[string]*PackageDefinitions{
			"model": {
				TypeDefinitions: map[string]*TypeSpecDef{
					"User": &userTypeSpec,
				},
			},
		},
	}
	assert.Equal(t, &userTypeSpec, pd.findTypeSpec("model", "User"))
	assert.Equal(t, nilTypeSpec, pd.findTypeSpec("others", "User"))

}

func TestFindPackagePathFromImports_MissingFileAndNilName(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		newPD func() *PackagesDefinitions
	}{
		{
			name:  "NewPackagesDefinitions",
			newPD: NewPackagesDefinitions,
		},
		{
			name: "zero-value PackagesDefinitions",
			newPD: func() *PackagesDefinitions {
				return &PackagesDefinitions{}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			pd := tc.newPD()

			missingFile := &ast.File{
				Name: &ast.Ident{Name: "geojson"},
			}
			assert.NotPanics(t, func() {
				matched, ext := pd.findPackagePathFromImports("geojson", missingFile)
				assert.Empty(t, matched)
				assert.Empty(t, ext)

				matched, ext = pd.findPackagePathFromImports("", missingFile)
				assert.Empty(t, matched)
				assert.Empty(t, ext)

				assert.Nil(t, pd.FindTypeSpec("geojson.FeatureCollection", missingFile))
				assert.Nil(t, pd.FindTypeSpec("FeatureCollection", missingFile))
			})

			nilNameFile := &ast.File{}
			assert.NotPanics(t, func() {
				matched, ext := pd.findPackagePathFromImports("geojson", nilNameFile)
				assert.Empty(t, matched)
				assert.Empty(t, ext)

				matched, ext = pd.findPackagePathFromImports("", nilNameFile)
				assert.Empty(t, matched)
				assert.Empty(t, ext)

				assert.Nil(t, pd.FindTypeSpec("geojson.FeatureCollection", nilNameFile))
				assert.Nil(t, pd.FindTypeSpec("FeatureCollection", nilNameFile))
			})

			assert.NotPanics(t, func() {
				assert.NoError(t, pd.CollectAstFile(token.NewFileSet(), "pkg", "pkg/a.go", nil, ParseAll))
			})
			assert.Empty(t, pd.files)

			pdForNilNameCollect := tc.newPD()
			assert.NotPanics(t, func() {
				assert.NoError(t, pdForNilNameCollect.CollectAstFile(token.NewFileSet(), "pkg", "pkg/a.go", &ast.File{}, ParseAll))
			})
			assert.Len(t, pdForNilNameCollect.files, 1)
		})
	}
}

func TestLoadExternalPackage_PopulatesFilesAndResolvesGenerics(t *testing.T) {
	origWD, err := os.Getwd()
	require.NoError(t, err)

	tmpDir := t.TempDir()
	extDir := filepath.Join(tmpDir, "ext")
	appDir := filepath.Join(tmpDir, "app")
	localSharedDir := filepath.Join(tmpDir, "localshared")

	files := map[string]string{
		filepath.Join(extDir, "go.mod"): `module example.com/ext

go 1.21
`,
		filepath.Join(extDir, "crs", "crs.go"): `package crs

type CRS struct {
	Code string ` + "`json:\"code\"`" + `
}
`,
		filepath.Join(extDir, "geojson", "types.go"): `package geojson

type Props struct {
	Title string ` + "`json:\"title\"`" + `
}

type Box[T any] struct {
	Value T ` + "`json:\"value\"`" + `
}
`,
		filepath.Join(extDir, "geojson", "geojson.go"): `package geojson

import "example.com/ext/crs"

type GenericCollection[T any] struct {
	Items  []T          ` + "`json:\"items\"`" + `
	Bounds Box[float64] ` + "`json:\"bounds\"`" + `
}

type FeatureCollection GenericCollection[Props]

type Feature struct {
	Geometry Props   ` + "`json:\"geometry\"`" + `
	Ref      crs.CRS ` + "`json:\"ref\"`" + `
}

// ExternalHandler should not be scanned when loaded as model-only external dependency.
// @Summary external handler
// @Router /external-should-not-parse [get]
func ExternalHandler() {}
`,
		filepath.Join(extDir, "shared", "shared.go"): `package shared

type Item struct {
	ExternalID string ` + "`json:\"externalId\"`" + `
}
`,
		filepath.Join(localSharedDir, "shared.go"): `package shared

type Item struct {
	LocalID int ` + "`json:\"localId\"`" + `
}
`,
		filepath.Join(appDir, "go.mod"): `module example.com/app

go 1.21

require example.com/ext v0.0.0

replace example.com/ext => ../ext
`,
		filepath.Join(appDir, "main.go"): `package main

import _ "example.com/app/api"

// @title Example API
// @version 1.0
// @BasePath /v1
func main() {}
`,
		filepath.Join(appDir, "api", "api.go"): `package api

import "example.com/ext/geojson"

// GetFeatures returns a feature collection.
// @Summary get features
// @Produce json
// @Success 200 {object} geojson.FeatureCollection
// @Success 201 {object} geojson.Feature
// @Router /features [get]
func GetFeatures() {}
`,
	}

	for path, content := range files {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	}

	require.NoError(t, os.Chdir(appDir))
	t.Cleanup(func() {
		_ = os.Chdir(origWD)
	})

	cwd, err := os.Getwd()
	require.NoError(t, err)

	absAPIPath := filepath.Join(cwd, "api", "api.go")
	absGeojsonPath := filepath.Clean(filepath.Join(cwd, "..", "ext", "geojson", "geojson.go"))
	absGeojsonTypesPath := filepath.Clean(filepath.Join(cwd, "..", "ext", "geojson", "types.go"))
	absCrsPath := filepath.Clean(filepath.Join(cwd, "..", "ext", "crs", "crs.go"))
	absLocalSharedPath := filepath.Clean(filepath.Join(cwd, "..", "localshared", "shared.go"))

	t.Run("Direct loadExternalPackage ParseTypes and RangeFiles parity", func(t *testing.T) {
		p := New(SetParseDependency(1))
		require.NoError(t, p.packages.ParseFile("example.com/app/api", absAPIPath, nil, ParseAll))

		p.parsedSchemas, err = p.packages.ParseTypes()
		require.NoError(t, err)

		apiPkg := p.packages.packages["example.com/app/api"]
		require.NotNil(t, apiPkg)
		apiFile := apiPkg.Files[absAPIPath]
		require.NotNil(t, apiFile)

		var fcDef *TypeSpecDef
		require.NotPanics(t, func() {
			fcDef = p.packages.FindTypeSpec("geojson.FeatureCollection", apiFile)
		})
		require.NotNil(t, fcDef)
		assert.Equal(t, "example.com/ext/geojson", fcDef.PkgPath)

		expectedExtFiles := []struct {
			pkgPath  string
			filePath string
		}{
			{pkgPath: "example.com/ext/geojson", filePath: absGeojsonPath},
			{pkgPath: "example.com/ext/geojson", filePath: absGeojsonTypesPath},
			{pkgPath: "example.com/ext/crs", filePath: absCrsPath},
		}
		for _, ef := range expectedExtFiles {
			pkg := p.packages.packages[ef.pkgPath]
			require.NotNil(t, pkg, "expected package %s", ef.pkgPath)
			astFile := pkg.Files[ef.filePath]
			require.NotNil(t, astFile, "expected file %s in package %s", ef.filePath, ef.pkgPath)
			info, ok := p.packages.files[astFile]
			require.True(t, ok, "expected %s in pkgDefs.files", ef.filePath)
			assert.Equal(t, ef.pkgPath, info.PackagePath)
			assert.Equal(t, ParseFlag(ParseModels), info.ParseFlag)
		}

		require.NotPanics(t, func() {
			err = p.packages.RangeFiles(p.ParseRouterAPIInfo)
		})
		require.NoError(t, err)

		swagger := p.GetSwagger()
		assert.Contains(t, swagger.Definitions, "geojson.FeatureCollection")
		assert.Contains(t, swagger.Definitions, "geojson.Feature")
		assert.Contains(t, swagger.Definitions, "geojson.Props")
		assert.Contains(t, swagger.Definitions, "geojson.Box-float64")
		assert.Contains(t, swagger.Definitions, "crs.CRS")

		assert.Contains(t, swagger.Paths.Paths, "/features")
		assert.NotContains(t, swagger.Paths.Paths, "/external-should-not-parse")
	})

	t.Run("Pre-loaded package preservation and deduplication", func(t *testing.T) {
		p := New(SetParseDependency(1))

		fset := token.NewFileSet()
		crsAstFile, parseErr := goparser.ParseFile(fset, absCrsPath, nil, goparser.ParseComments)
		require.NoError(t, parseErr)

		require.NoError(t, p.packages.CollectAstFile(fset, "example.com/ext/crs", absCrsPath, crsAstFile, ParseAll))
		require.Equal(t, ParseFlag(ParseAll), p.packages.files[crsAstFile].ParseFlag)

		require.NoError(t, p.packages.loadExternalPackage("example.com/ext/geojson"))

		crsPkg := p.packages.packages["example.com/ext/crs"]
		require.NotNil(t, crsPkg)
		assert.Same(t, crsAstFile, crsPkg.Files[absCrsPath])
		require.NotNil(t, p.packages.files[crsAstFile])
		assert.Equal(t, ParseFlag(ParseAll), p.packages.files[crsAstFile].ParseFlag)
		assert.Equal(t, "example.com/ext/crs", p.packages.files[crsAstFile].PackagePath)

		var crsCount int
		for _, info := range p.packages.files {
			if info.Path == absCrsPath {
				crsCount++
			}
		}
		assert.Equal(t, 1, crsCount)

		geojsonPkg := p.packages.packages["example.com/ext/geojson"]
		require.NotNil(t, geojsonPkg)
		geojsonAstFile := geojsonPkg.Files[absGeojsonPath]
		require.NotNil(t, geojsonAstFile)
		assert.Equal(t, ParseFlag(ParseModels), p.packages.files[geojsonAstFile].ParseFlag)
	})

	t.Run("Post-removeAllNotUniqueTypes collision preserves nil tombstone and resolves both types", func(t *testing.T) {
		p := New(SetParseDependency(1))
		require.NoError(t, p.packages.ParseFile("example.com/app/localshared", absLocalSharedPath, nil, ParseAll))

		p.parsedSchemas, err = p.packages.ParseTypes()
		require.NoError(t, err)

		localCallerFile, parseErr := goparser.ParseFile(token.NewFileSet(), "local_caller.go", `package caller
import "example.com/app/localshared"
var _ = localshared.Item{}
`, goparser.ParseComments)
		require.NoError(t, parseErr)

		extCallerFile, parseErr := goparser.ParseFile(token.NewFileSet(), "ext_caller.go", `package caller
import "example.com/ext/shared"
var _ = shared.Item{}
`, goparser.ParseComments)
		require.NoError(t, parseErr)

		extFromLookup := p.packages.FindTypeSpec("shared.Item", extCallerFile)
		require.NotNil(t, extFromLookup)
		assert.Equal(t, "example.com/ext/shared", extFromLookup.PkgPath)
		assert.True(t, extFromLookup.NotUnique)

		tombstone, hasKey := p.packages.uniqueDefinitions["shared.Item"]
		assert.True(t, hasKey)
		assert.Nil(t, tombstone)

		localDef := p.packages.FindTypeSpec("shared.Item", localCallerFile)
		require.NotNil(t, localDef)
		assert.Equal(t, "example.com/app/localshared", localDef.PkgPath)
		assert.True(t, localDef.NotUnique)

		extDef := p.packages.FindTypeSpec("shared.Item", extCallerFile)
		require.NotNil(t, extDef)
		assert.Equal(t, "example.com/ext/shared", extDef.PkgPath)

		assert.Same(t, localDef, p.packages.FindTypeSpec("Item", localDef.File))
		assert.Same(t, extDef, p.packages.FindTypeSpec("Item", extDef.File))

		localSchema, err := p.ParseDefinition(localDef)
		require.NoError(t, err)
		require.NotNil(t, localSchema)
		assert.Contains(t, localSchema.Properties, "localId")

		extSchema, err := p.ParseDefinition(extDef)
		require.NoError(t, err)
		require.NotNil(t, extSchema)
		assert.Contains(t, extSchema.Properties, "externalId")

		thirdAstFile, parseErr := goparser.ParseFile(token.NewFileSet(), "third.go", `package shared
type Item struct {
	ThirdID bool `+"`json:\"thirdId\"`"+`
}
`, goparser.ParseComments)
		require.NoError(t, parseErr)
		p.packages.parseTypesFromFile(thirdAstFile, "example.com/third/shared", nil)

		thirdDef := p.packages.findTypeSpec("example.com/third/shared", "Item")
		require.NotNil(t, thirdDef)
		assert.True(t, thirdDef.NotUnique)
	})

	t.Run("Full Parser.ParseAPI with ParseUsingGoList and ParseDependency 1 and 3", func(t *testing.T) {
		p1 := New(ParseUsingGoList(true), SetParseDependency(1))
		require.NoError(t, p1.ParseAPI(".", "main.go", defaultParseDepth))

		swagger1 := p1.GetSwagger()
		assert.Contains(t, swagger1.Definitions, "geojson.FeatureCollection")
		assert.Contains(t, swagger1.Definitions, "geojson.Feature")
		assert.Contains(t, swagger1.Definitions, "geojson.Props")
		assert.Contains(t, swagger1.Definitions, "geojson.Box-float64")
		assert.Contains(t, swagger1.Definitions, "crs.CRS")
		assert.Contains(t, swagger1.Paths.Paths, "/features")
		assert.NotContains(t, swagger1.Paths.Paths, "/external-should-not-parse")

		p3 := New(ParseUsingGoList(true), SetParseDependency(3))
		require.NoError(t, p3.ParseAPI(".", "main.go", defaultParseDepth))

		swagger3 := p3.GetSwagger()
		assert.Contains(t, swagger3.Definitions, "geojson.FeatureCollection")
		assert.Contains(t, swagger3.Definitions, "geojson.Feature")
		assert.Contains(t, swagger3.Definitions, "geojson.Props")
		assert.Contains(t, swagger3.Definitions, "geojson.Box-float64")
		assert.Contains(t, swagger3.Definitions, "crs.CRS")
		assert.Contains(t, swagger3.Paths.Paths, "/features")
	})
}
