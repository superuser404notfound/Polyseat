package seat

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// layout writes files under a fresh root and points hostRoot at it.
func layout(t *testing.T, files map[string]string) string {
	t.Helper()

	root := t.TempDir()
	for name, body := range files {
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	old := hostRoot
	hostRoot = root
	t.Cleanup(func() { hostRoot = old })

	return root
}

const archICD = `{
    "file_format_version" : "1.0.1",
    "ICD": {
        "library_path": "libGLX_nvidia.so.0",
        "api_version" : "1.4.357"
    }
}
`

func libraryPath(t *testing.T, manifest []byte) (string, string) {
	t.Helper()

	var m struct {
		ICD struct {
			LibraryPath string `json:"library_path"`
			APIVersion  string `json:"api_version"`
		}
	}
	if err := json.Unmarshal(manifest, &m); err != nil {
		t.Fatalf("pushed manifest does not parse: %v\n%s", err, manifest)
	}

	return m.ICD.LibraryPath, m.ICD.APIVersion
}

// TestICDOnEveryLayout is the bug from 2026-12-18: a host with the manifest
// anywhere but Arch's path gave its seats no Vulkan.
func TestICDOnEveryLayout(t *testing.T) {
	for _, name := range []string{
		"usr/share/vulkan/icd.d/nvidia_icd.json",
		"etc/vulkan/icd.d/nvidia_icd.json",
		"usr/share/vulkan/icd.d/nvidia_icd.x86_64.json",
		"usr/local/share/vulkan/icd.d/nvidia_icd.json",
	} {
		t.Run(name, func(t *testing.T) {
			root := layout(t, map[string]string{name: archICD})

			manifest, from, err := hostNvidiaICD()
			if err != nil {
				t.Fatalf("not found: %v", err)
			}

			if from != filepath.Join(root, name) {
				t.Errorf("read %s", from)
			}

			lib, api := libraryPath(t, manifest)
			if lib != "libGLX_nvidia.so.0" || api != "1.4.357" {
				t.Errorf("got %q %q", lib, api)
			}
		})
	}
}

// TestICDPrefersEtc follows the loader: /etc overrides /usr/share.
func TestICDPrefersEtc(t *testing.T) {
	layout(t, map[string]string{
		"usr/share/vulkan/icd.d/nvidia_icd.json": archICD,
		"etc/vulkan/icd.d/nvidia_icd.json": `{"file_format_version":"1.0.0",
			"ICD":{"library_path":"libGLX_nvidia.so.0","api_version":"1.3.999"}}`,
	})

	manifest, _, err := hostNvidiaICD()
	if err != nil {
		t.Fatal(err)
	}

	if _, api := libraryPath(t, manifest); api != "1.3.999" {
		t.Errorf("took the /usr/share one: %s", api)
	}
}

// TestICDAbsolutePathMadeBare: a host path such as /usr/lib64 means nothing in
// an Arch seat, and would also keep 32 bit games off the GPU.
func TestICDAbsolutePathMadeBare(t *testing.T) {
	layout(t, map[string]string{
		"usr/share/vulkan/icd.d/nvidia_icd.x86_64.json": `{"file_format_version":"1.0.1",
			"ICD":{"library_path":"/usr/lib64/libGLX_nvidia.so.0","api_version":"1.4.357"}}`,
	})

	manifest, _, err := hostNvidiaICD()
	if err != nil {
		t.Fatal(err)
	}

	if lib, _ := libraryPath(t, manifest); lib != "libGLX_nvidia.so.0" {
		t.Errorf("library_path %q", lib)
	}
}

func TestICDMissingOrBroken(t *testing.T) {
	layout(t, nil)

	if _, _, err := hostNvidiaICD(); err == nil {
		t.Error("an empty host has no manifest")
	}

	layout(t, map[string]string{"etc/vulkan/icd.d/nvidia_icd.json": "{}"})

	if _, _, err := hostNvidiaICD(); err == nil {
		t.Error("a manifest without ICD section was accepted")
	}
}

// TestNGXOnEveryLayout covers the DLSS half, which had the same Arch path in it.
func TestNGXOnEveryLayout(t *testing.T) {
	for _, dir := range nvidiaLibDirs {
		t.Run(dir, func(t *testing.T) {
			root := layout(t, map[string]string{
				dir + "/libnvidia-ngx.so.620.85.02": "elf",
				dir + "/nvidia/wine/nvngx.dll":      "dll",
			})

			if err := os.Symlink("libnvidia-ngx.so.620.85.02",
				filepath.Join(root, dir, "libnvidia-ngx.so.1")); err != nil {
				t.Fatal(err)
			}

			lib, wine := hostNGX()
			if lib != filepath.Join(root, dir, "libnvidia-ngx.so.620.85.02") {
				t.Errorf("lib %q", lib)
			}

			if wine != filepath.Join(root, dir, "nvidia/wine") {
				t.Errorf("wine %q", wine)
			}
		})
	}

	layout(t, nil)

	if lib, wine := hostNGX(); lib != "" || wine != "" {
		t.Errorf("empty host gave %q %q", lib, wine)
	}
}
