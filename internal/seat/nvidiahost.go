package seat

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
)

// hostRoot is where the host's driver files are looked up, a variable so that a
// test can lay out the file tree of another distribution there.
var hostRoot = "/"

// nvidiaICDCandidates are the places a host keeps NVIDIA's Vulkan manifest, in
// the order the Vulkan loader itself searches them: /etc before /usr/local
// before /usr.
//
// Only the Arch path used to be read, and on every other layout the seat came
// up without Vulkan. Reported on 2026-12-18 by someone whose host had it under
// /etc/vulkan/icd.d, which is where NVIDIA's own .run installer puts it.
// Fedora's packages name it nvidia_icd.x86_64.json, beside an i686 twin that is
// deliberately not on this list: one manifest is pushed, and it must be the
// 64 bit one.
var nvidiaICDCandidates = []string{
	"etc/vulkan/icd.d/nvidia_icd.json",
	"etc/vulkan/icd.d/nvidia_icd.x86_64.json",
	"usr/local/share/vulkan/icd.d/nvidia_icd.json",
	"usr/local/share/vulkan/icd.d/nvidia_icd.x86_64.json",
	"usr/share/vulkan/icd.d/nvidia_icd.json",
	"usr/share/vulkan/icd.d/nvidia_icd.x86_64.json",
}

// hostNvidiaICD is the Vulkan manifest to put into a seat, built from the
// host's, and the host file it came from.
//
// Copied rather than generated because it carries the running driver's API
// version. Only library_path is rewritten, to the bare file name: inside the
// seat the libraries are wherever libnvidia-container put them, which on an
// Arch container is never /usr/lib64 or /usr/lib/x86_64-linux-gnu, and a bare
// name is also what lets lib32 games resolve the 32 bit library through the
// same manifest, as on an Arch host.
func hostNvidiaICD() ([]byte, string, error) {
	for _, candidate := range nvidiaICDCandidates {
		file := filepath.Join(hostRoot, candidate)

		data, err := os.ReadFile(file)
		if os.IsNotExist(err) {
			continue
		}

		if err != nil {
			return nil, file, err
		}

		manifest, err := bareICD(data)
		if err != nil {
			return nil, file, fmt.Errorf("%s: %w", file, err)
		}

		return manifest, file, nil
	}

	return nil, "", fmt.Errorf("none of %d known places has one", len(nvidiaICDCandidates))
}

// bareICD rewrites library_path to its base name and leaves everything else in
// the manifest as the driver wrote it.
func bareICD(data []byte) ([]byte, error) {
	var manifest map[string]any
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("not a Vulkan manifest: %w", err)
	}

	icd, ok := manifest["ICD"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("not a Vulkan manifest: no ICD section")
	}

	lib, ok := icd["library_path"].(string)
	if !ok || lib == "" {
		return nil, fmt.Errorf("not a Vulkan manifest: no library_path")
	}

	icd["library_path"] = path.Base(lib)

	out, err := json.MarshalIndent(manifest, "", "    ")
	if err != nil {
		return nil, err
	}

	return append(out, '\n'), nil
}

// nvidiaLibDirs are the directories a host's 64 bit driver libraries live in:
// Arch, Fedora, Debian and Ubuntu, in that order.
var nvidiaLibDirs = []string{
	"usr/lib",
	"usr/lib64",
	"usr/lib/x86_64-linux-gnu",
}

// hostNGX is the host's libnvidia-ngx, resolved to the versioned file, and the
// directory with the driver's wine DLLs for it. Either is empty when the host
// does not have it.
//
// The DLLs sit in nvidia/wine beside the driver libraries on every layout this
// knows, so the same list of directories answers both.
func hostNGX() (lib, wine string) {
	for _, dir := range nvidiaLibDirs {
		real, err := filepath.EvalSymlinks(filepath.Join(hostRoot, dir, "libnvidia-ngx.so.1"))
		if err == nil {
			lib = real

			break
		}
	}

	for _, dir := range nvidiaLibDirs {
		candidate := filepath.Join(hostRoot, dir, "nvidia/wine")

		dlls, _ := filepath.Glob(filepath.Join(candidate, "*.dll"))
		if len(dlls) > 0 {
			wine = candidate

			break
		}
	}

	return lib, wine
}
