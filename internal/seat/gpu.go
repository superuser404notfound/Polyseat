package seat

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/superuser404notfound/Polyseat/internal/incusx"
)

// Vendor is the graphics stack a seat is built against.
//
// It is a property of the host rather than of a seat: every seat on one
// machine gets the same card, so the daemon reads it once at startup and hands
// it to every provisioning run. Giving each seat its own card is a different
// feature and would belong in the seat record, not here.
type Vendor string

const (
	// VendorNVIDIA is the proprietary driver, injected into the container from
	// the host by libnvidia-container. Encoding is NVENC.
	VendorNVIDIA Vendor = "nvidia"

	// VendorAMD is amdgpu on the host and Mesa inside the seat. Encoding is
	// VA-API, which on Linux is the only hardware path AMD has: AMF exists on
	// Windows only.
	VendorAMD Vendor = "amd"
)

// PCI vendor identifiers as sysfs reports them.
const (
	pciNVIDIA = "0x10de"
	pciAMD    = "0x1002"
)

// GPU is everything the seats need to know about the host's card.
type GPU struct {
	// Vendor decides the whole shape of provisioning: which packages go into
	// the seat, which container options are set, which environment the session
	// runs with and which encoder Sunshine is told to use.
	Vendor Vendor

	// RenderNode is the path both the host and the seat know it by, for
	// example /dev/dri/renderD128. Incus passes the device through under the
	// same name it has on the host, which is measured rather than assumed: a
	// seat here shows card1 and renderD128, exactly the host's names, with no
	// /dev/dri/by-path directory to fall back on. That is why this can be
	// written straight into Sunshine's adapter_name.
	RenderNode string

	// PCI is the address of the card, kept for the log line. Two cards of the
	// same vendor are otherwise indistinguishable in a message.
	PCI string

	// Driver is the kernel module bound to it, "nvidia" or "amdgpu". Read
	// rather than derived from Vendor, because it is the one field that
	// disagrees when something is wrong: an AMD card that came up on the
	// vesa or simpledrm fallback still has vendor 0x1002 and would look
	// healthy here.
	Driver string
}

// String is what the daemon log and the interface show.
func (g GPU) String() string {
	if g.Vendor == "" {
		return "no supported GPU"
	}

	return fmt.Sprintf("%s (%s, %s, %s)", g.Vendor, g.Driver, g.PCI, g.RenderNode)
}

// DetectGPU finds the card the seats will use.
//
// It walks the render nodes rather than the cards. A render node is exactly
// what a seat needs, so a device that has none cannot serve one: a server's
// management chip, a virtual KMS device and the simpledrm fallback all appear
// as cards and none of them can encode or render for anybody. Walking cards
// would let any of them be picked over the real GPU.
//
// root is the sysfs mount point, a parameter only so the tests can point it at
// a tree they built themselves. Production passes "/sys".
//
// With cards from both vendors present NVIDIA wins, because that is the path
// that has been run in anger; the message says the other one was seen, and
// config's gpu_render_node overrides the choice.
func DetectGPU(root string) (GPU, error) {
	found, err := supportedCards(root)
	if err != nil {
		return GPU{}, err
	}

	switch len(found) {
	case 0:
		return GPU{}, fmt.Errorf("no NVIDIA or AMD render node under %s/class/drm", root)
	case 1:
		return found[0], nil
	}

	for _, gpu := range found {
		if gpu.Vendor == VendorNVIDIA {
			return gpu, nil
		}
	}

	return found[0], nil
}

// supportedCards is every card in the machine a seat could be built on.
//
// The same walk DetectGPU picks its answer out of, kept separate because how
// many there are is a question of its own: with one card nothing in a seat can
// choose wrongly, and with two everything in it can.
func supportedCards(root string) ([]GPU, error) {
	nodes, err := filepath.Glob(filepath.Join(root, "class/drm/renderD*"))
	if err != nil {
		return nil, err
	}

	// Sorted, because a glob's order is the directory's order and two boots
	// picking different cards out of the same machine is exactly the kind of
	// drift this project has been bitten by before.
	sort.Strings(nodes)

	var found []GPU

	for _, node := range nodes {
		gpu, ok := readGPU(node)
		if !ok {
			continue
		}

		found = append(found, gpu)
	}

	return found, nil
}

// GPUAt describes one render node by path, for the config override.
//
// The override names a device rather than a vendor because a device is the
// unambiguous thing: on a machine with two cards, "amd" still does not say
// which one, and the vendor follows from the node anyway.
func GPUAt(root, node string) (GPU, error) {
	gpu, ok := readGPU(filepath.Join(root, "class/drm", filepath.Base(node)))
	if !ok {
		return GPU{}, fmt.Errorf("%s is not an NVIDIA or AMD render node", node)
	}

	return gpu, nil
}

// readGPU reads one /sys/class/drm/renderD* entry.
func readGPU(node string) (GPU, bool) {
	vendor, err := os.ReadFile(filepath.Join(node, "device/vendor"))
	if err != nil {
		return GPU{}, false
	}

	gpu := GPU{RenderNode: "/dev/dri/" + filepath.Base(node)}

	switch strings.TrimSpace(string(vendor)) {
	case pciNVIDIA:
		gpu.Vendor = VendorNVIDIA
	case pciAMD:
		gpu.Vendor = VendorAMD
	default:
		return GPU{}, false
	}

	// Both of these are decoration for the log, so a failure to read either
	// leaves the field empty rather than discarding a card that is otherwise
	// perfectly usable.
	if target, err := os.Readlink(filepath.Join(node, "device")); err == nil {
		gpu.PCI = filepath.Base(target)
	}

	if target, err := os.Readlink(filepath.Join(node, "device/driver")); err == nil {
		gpu.Driver = filepath.Base(target)
	}

	return gpu, true
}

// stack is what one vendor needs, in one place.
//
// Gathered into a value rather than spread through the provisioning steps as
// if-else, because the steps are the thing that is easy to get half right: the
// seat that gets AMD packages but keeps NVIDIA's GBM_BACKEND starts, streams
// and encodes in software, which is the failure mode this project has spent
// the most time on. With the whole answer in one struct, a vendor is either
// described or it is not.
type stack struct {
	// config are the Incus instance keys for a seat on this vendor.
	config map[string]string

	// devices are Incus devices for a seat on this vendor, merged over the
	// vendor neutral ones. A nil entry takes that device off, for the same
	// reason nvidia.runtime is written as false on AMD rather than left out.
	devices map[string]map[string]string

	// packages go into the seat alongside the vendor neutral set.
	packages []string

	// driverFlags tell pacman the graphics driver is already present. Only
	// NVIDIA needs them, see driverFlags below.
	driverFlags []string

	// env is the systemd drop-in the session units get. Written as a drop-in
	// rather than into the units so that the units themselves stay the same
	// file on every machine.
	env []string

	// encoder is what Sunshine is told to use. Left to Sunshine's own probing
	// it would usually land on the right one, but "usually" is how a seat ends
	// up on libx264 without anybody noticing.
	encoder string

	// adapter is written to Sunshine's adapter_name. Empty means the option is
	// left out entirely.
	adapter string
}

// stackFor returns the whole answer for one card.
func stackFor(gpu GPU) stack {
	switch gpu.Vendor {
	case VendorAMD:
		return stack{
			config: map[string]string{
				// Set to false rather than left out. Incus merges what it is
				// given, so a seat that was built on this machine while an
				// NVIDIA card was in it would otherwise keep the injection
				// switched on, and libnvidia-container would fail the seat's
				// start over a driver that is no longer there.
				"nvidia.runtime": "false",
			},

			// Taken off for the same reason. It points at a directory the
			// NVIDIA driver package owns, which an AMD host does not have.
			devices: withControlNodes(map[string]map[string]string{
				profilesDevice: nil,
			}, false),

			// Mesa is already in the vendor neutral set, and since Arch folded
			// libva-mesa-driver into it (mesa 1:24.2.7-1 replaces it), that
			// one package carries radeonsi_drv_video.so, which is the VA-API
			// encoder itself. What is missing from the neutral set is Vulkan
			// for the games and the 32 bit half of both, because a good many
			// games are still 32 bit and would otherwise run on llvmpipe.
			//
			// libva-utils is here for vainfo alone: it is the one command that
			// answers "will this card encode?" before anybody tries to play.
			packages: []string{
				"vulkan-radeon", "lib32-vulkan-radeon",
				"lib32-mesa", "libva-utils",
			},

			// No pacman flags at all. On NVIDIA the driver arrives as injected
			// files that a package would collide with; on AMD the driver is a
			// package, so the virtual providers must resolve normally. Telling
			// pacman the driver is already installed here would leave the seat
			// with no driver at all.
			driverFlags: nil,

			// GBM_BACKEND and __GLX_VENDOR_LIBRARY_NAME are deliberately
			// absent: they are the NVIDIA vendor's names, and setting them on
			// Mesa points GBM at a backend that is not there.
			//
			// LIBVA_DRIVER_NAME is deliberately absent too. libva derives the
			// driver from the kernel driver name and gets radeonsi right on
			// its own; pinning it would be one more thing to be wrong on the
			// pre GCN cards that still want r600.
			env: []string{
				// Which card the compositor renders on. Redundant on a machine
				// with one card and the whole answer on a machine with two,
				// which is precisely the machine somebody testing this will
				// have.
				"WLR_RENDER_DRM_DEVICE=" + gpu.RenderNode,
			},

			// VA-API is the only hardware encoder AMD has on Linux. AMF is a
			// Windows library and Sunshine's amf option cannot be reached from
			// here at all.
			encoder: "vaapi",

			// Named explicitly because Sunshine picks the first card it finds
			// otherwise, and a machine with two would be a coin toss.
			adapter: gpu.RenderNode,
		}

	default:
		return stack{
			config: map[string]string{
				"nvidia.runtime":             "true",
				"nvidia.driver.capabilities": "all",
			},
			devices: withControlNodes(map[string]map[string]string{
				profilesDevice: profilesMount(),
			}, true),
			packages:    nil,
			driverFlags: driverFlags,
			env: []string{
				"GBM_BACKEND=nvidia-drm",
				"__GLX_VENDOR_LIBRARY_NAME=nvidia",
			},
			encoder: "nvenc",
			adapter: "",
		}
	}
}

// controlNodes are the NVIDIA character devices that are not a card: the
// driver's control node, the unified memory nodes CUDA and NVENC open, and
// modeset. The Incus device for each is named after the node.
var controlNodes = []string{"nvidiactl", "nvidia-uvm", "nvidia-uvm-tools", "nvidia-modeset"}

// controlNodeDevice is the Incus device that lets a seat open one of them.
//
// Incus used to make this unnecessary and since 7.7 does not. Its gpu device
// leaves these nodes to the NVIDIA hook whenever nvidia.runtime is on, and
// until 7.6 it told the hook NVIDIA_VISIBLE_DEVICES=none, so the hook brought
// libraries and no devices. 7.7 tells it the card's UUID instead, and the hook
// then mounts the nodes into the seat. In an unprivileged container it does
// that with --no-cgroups, so the nodes are there and the device cgroup still
// refuses them: open(2) on /dev/nvidiactl gives EPERM on a node that says 0666,
// while /dev/nvidia0, which the gpu device allows itself, opens. Measured on
// 2026-11-29 after the host went from Incus 7.6.0 to 7.7.0: nvidia-smi in the
// seat said "Failed to initialize NVML: Unknown Error", EGL could not list a
// device, Sway exited at once and systemd restarted it four hundred times, and
// the seat sat in "starting" because Sunshine waits for Sway. With these four
// devices the same seat came up on NVENC.
//
// A unix-char device per node is what Incus itself writes for them when the
// runtime is off, see getNvidiaNonCardDevices in its gpu_physical.go, so this
// is the allow rule Incus would have made, made by name. On a 7.6 host it is
// Incus that creates the nodes from these devices, which is just as good.
//
// required=false because the uvm nodes and modeset only exist once something
// has loaded those modules, and a seat that refuses to start over a missing
// uvm node is worse than one that starts and gets it when it appears. mode
// 0666 for the same reason the gpu device has it.
//
// These cannot be added to a running container while the hook has mounted the
// nodes: Incus tries to mount each one live, fails on the mount that is
// already there and rolls the whole update back. See stepGPU, which stops the
// seat for them.
func controlNodeDevice(node string) map[string]string {
	return map[string]string{
		"type":     "unix-char",
		"source":   "/dev/" + node,
		"path":     "/dev/" + node,
		"mode":     "0666",
		"required": "false",
	}
}

// withControlNodes adds the control node devices to a vendor's devices, or
// on a card that is not NVIDIA takes them off, the way profilesDevice is.
func withControlNodes(devices map[string]map[string]string, nvidia bool) map[string]map[string]string {
	for _, node := range controlNodes {
		if nvidia {
			devices[node] = controlNodeDevice(node)
		} else {
			devices[node] = nil
		}
	}

	return devices
}

// coldDevices is the part of a vendor's devices that a running seat cannot
// be given, which is the control nodes.
func coldDevices(s stack) map[string]map[string]string {
	cold := map[string]map[string]string{}

	for _, node := range controlNodes {
		if dev, ok := s.devices[node]; ok {
			cold[node] = dev
		}
	}

	return cold
}

// profilesDevice is the Incus device carrying NVIDIA's application profiles.
const profilesDevice = "nvidia-profiles"

// profilesDir is where the NVIDIA driver package keeps them, on the host and,
// once this is mounted, in the seat.
const profilesDir = "/usr/share/nvidia"

// profilesMount puts the host's application profiles into an NVIDIA seat.
//
// libnvidia-container brings the driver's libraries and nothing of
// /usr/share/nvidia, and the driver reads its built in profiles from there:
// nvidia-application-profiles-<version>-rc, the last entry of the search order
// in the driver README. Without that file a seat runs every process with no
// profile at all. The one that matters here is "No VidMem Reuse"
// (GLVidHeapReuseRatio 0), which NVIDIA applies to Xwayland and to anything
// linked against libwlroots, sway included. Without it the GL driver keeps
// video memory a compositor has freed for later reuse instead of giving it
// back. Measured in joser on 2026-09-27: sway at 1920x1080 held 47 MiB, and
// after switching the output through 3840x2160 and 2560x1440 back to 1920x1080
// it held 187 MiB and stayed there. With this mount, the same seat and the same
// switches, sway started at 26 MiB and ended at 42 MiB, and a second round left
// it there. Every seat on a card paid the difference, and a client that
// connects in 4K was all it took.
//
// The driver says whether it found the file when asked to:
// __GL_APPLICATION_PROFILE_LOG=1 prints one "Parsing file" line per file it
// reads, and without this mount the only one is the stub libnvidia-container
// writes into /etc/nvidia/nvidia-application-profiles-rc.d.
//
// The directory rather than the file. The file name carries the driver version,
// so a device naming the file would point at nothing after the next driver
// update, while the directory is the same path on every version and shows
// whatever the host has installed now. That is always the version whose
// libraries the injection brings, so the two cannot drift apart.
//
// Read only, because nothing in a seat has any business writing the host's
// driver files, and required=false because a host whose distribution keeps the
// directory elsewhere, or not at all, should get a seat without profiles rather
// than a seat that does not start. No package in a seat installs into the
// directory: the driver is never a package there, see driverFlags.
func profilesMount() map[string]string {
	return map[string]string{
		"type":     "disk",
		"source":   profilesDir,
		"path":     profilesDir,
		"readonly": "true",
		"required": "false",
	}
}

// dropIn renders the environment as a systemd drop-in.
func (s stack) dropIn() []byte {
	var b strings.Builder

	b.WriteString("# Polyseat: the graphics stack this machine has.\n")
	b.WriteString("# Written by polyseatd, changes are overwritten.\n")
	b.WriteString("[Service]\n")

	for _, line := range s.env {
		b.WriteString("Environment=" + line + "\n")
	}

	return []byte(b.String())
}

// gpuDevice is the Incus device that puts a card inside a seat.
//
// Left to itself the device passes every card in the host through, and on a
// machine with one card that is the same thing. On a machine with two it is
// not, and the difference is the whole of issue #3. Three things inside a seat
// have to agree about which card, and only two of them are told: the compositor
// through WLR_RENDER_DRM_DEVICE and Sunshine through adapter_name. The third is
// the game, which takes whatever its loader offers first, so a seat can end up
// rendering on one card and compositing and encoding on the other, with every
// frame crossing the bus twice on its way to the client.
//
// Naming the card is the answer rather than pointing the game at it with an
// environment variable, because a seat with one render node in it has nothing
// left to get wrong: wlroots, Sunshine, Vulkan and anything else all see the
// one device.
//
// The address is only written where it can matter, and only when the machine
// still has that card. A PCI address that matches nothing is not ignored by
// Incus, it refuses to start the container:
//
//	Failed to start device "gpu": Invalid PCI address (no device found): 0000:09:00.0
//
// which is measured, and which would turn a card moved to another slot into a
// seat that cannot be started at all. So the guard is not belt and braces: it
// is the difference between this being safe and this being a trap.
func gpuDevice(root string, gpu GPU, all bool) map[string]string {
	device := map[string]string{
		// mode=0666 so the player can open the render node. Without it the
		// nodes arrive as root:root 0660.
		"type": "gpu", "mode": "0666",
	}

	// The machine that wants both cards in the seat, which is config's
	// GPUAllCards and which says there what it costs. Asked first, so that
	// switching it on takes the address off a seat that already has one.
	if all || gpu.PCI == "" {
		return device
	}

	cards, err := supportedCards(root)
	if err != nil || len(cards) < 2 {
		return device
	}

	for _, card := range cards {
		if card.PCI == gpu.PCI {
			device["pci"] = gpu.PCI

			break
		}
	}

	return device
}

// ensureCard makes a seat's gpu device name the card this machine picked.
//
// Before a start and not only while provisioning, for the reason
// ensureManagement is called there too: a seat built when this machine had one
// card, or had two of them the other way round, is then repaired by a restart
// rather than by being built again. It is also what takes the address back off
// when a card is removed, which Incus answers by refusing to start the
// container at all.
//
// Idempotent and quiet. On a machine with one card in it this reads one
// instance and writes nothing.
func ensureCard(ctx context.Context, client *incusx.Client, name string, gpu GPU, all bool, log Logger) error {
	device := gpuDevice("/sys", gpu, all)

	changed, err := client.Configure(ctx, name, nil, map[string]map[string]string{
		"gpu": device,
	})
	if err != nil {
		return fmt.Errorf("name the card this seat uses: %w", err)
	}

	if !changed || log == nil {
		return nil
	}

	if pci := device["pci"]; pci != "" {
		log("this machine has more than one card, so this seat is given %s alone", pci)
	} else {
		log("this seat is given every card this machine has")
	}

	return nil
}

// ensureVendorDevices gives a stopped seat the devices its card's vendor
// needs, see stackFor.
//
// Before a start, for the reason ensureCard is: a seat built before a device
// was added here, which on 2026-11-29 was every seat on every NVIDIA host once
// Incus 7.7 arrived, is repaired by being started rather than by being built
// again. Only while the container is stopped, because the control nodes cannot
// go into a running one, see controlNodeDevice.
//
// Idempotent and quiet when nothing is missing.
func ensureVendorDevices(ctx context.Context, client *incusx.Client, name string, gpu GPU, log Logger) error {
	changed, err := client.Configure(ctx, name, nil, stackFor(gpu).devices)
	if err != nil {
		return fmt.Errorf("give the seat the devices its card needs: %w", err)
	}

	if changed && log != nil {
		log("this seat was missing devices its card needs, they are added now")
	}

	return nil
}
