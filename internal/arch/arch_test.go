package arch_test

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Architecture rules:
//
//   cmd/sd-saves  →  internal/drive/auth, internal/locale
//   drive/auth    →  internal/locale  (only internal dep allowed)
//   config        →  (no internal deps — leaf package)
//   locale        →  (no internal deps — leaf package)

const module = "sd-saves"

type pkgInfo struct {
	ImportPath string
	Imports    []string
}

func internalImports(t *testing.T, pkg string) []string {
	t.Helper()
	out, err := exec.Command("go", "list", "-json", pkg).Output()
	if err != nil {
		t.Fatalf("go list %s: %v", pkg, err)
	}
	var info pkgInfo
	if err := json.Unmarshal(out, &info); err != nil {
		t.Fatalf("parsing go list output: %v", err)
	}
	var result []string
	for _, imp := range info.Imports {
		if strings.HasPrefix(imp, module+"/") {
			result = append(result, imp)
		}
	}
	return result
}

func TestLocale_IsLeafPackage(t *testing.T) {
	imps := internalImports(t, module+"/internal/locale")
	assert.Empty(t, imps, "locale must not import any internal package")
}

func TestConfig_IsLeafPackage(t *testing.T) {
	imps := internalImports(t, module+"/internal/config")
	assert.Empty(t, imps, "config must not import any internal package")
}

func TestDriveAuth_MayOnlyImportLocale(t *testing.T) {
	for _, imp := range internalImports(t, module+"/internal/drive/auth") {
		assert.Equal(t, module+"/internal/locale", imp,
			"drive/auth may only import internal/locale as an internal dependency")
	}
}
