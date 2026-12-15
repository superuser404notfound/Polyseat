package seat

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/superuser404notfound/Polyseat/internal/incusx"
)

// AppsPath is the list Moonlight shows when it connects to a seat.
const AppsPath = "/home/" + Player + "/.config/sunshine/apps.json"

// launcher is something Polyseat knows how to offer in that list.
//
// A seat is not a desktop somebody sits at, so the app list is the menu: it is
// what a gamepad can navigate before a stream even starts, and for a client
// without a keyboard it is the only menu there is. A launcher that is
// installed and missing from here is effectively not installed.
//
// Both a native binary and a Flathub id per entry, because either can be true
// in the same seat. Steam is installed as an Arch package during provisioning;
// everything else is normally a flatpak the player installed themselves, which
// is exactly the case that has to keep working without the daemon being told.
type launcher struct {
	Name    string
	Binary  string
	Flatpak string
}

// launchers is the set Polyseat looks for. Deliberately a fixed list rather
// than a scan of .desktop files: an app list assembled from everything
// installed fills up with uninstallers and configuration tools, and picking
// the wrong entry in Moonlight means reconnecting to find out.
var launchers = []launcher{
	{Name: "Heroic", Binary: "heroic", Flatpak: "com.heroicgameslauncher.hgl"},
	{Name: "Lutris", Binary: "lutris", Flatpak: "net.lutris.Lutris"},
	{Name: "Faugus", Binary: "faugus-launcher", Flatpak: "io.github.Faugus.faugus-launcher"},
	{Name: "Bottles", Flatpak: "com.usebottles.bottles"},
	{Name: "itch", Flatpak: "io.itch.itch"},
	{Name: "Prism Launcher", Binary: "prismlauncher", Flatpak: "org.prismlauncher.PrismLauncher"},
	{Name: "RetroArch", Binary: "retroarch", Flatpak: "org.libretro.RetroArch"},
}

// stockApps are entries Sunshine ships that have no meaning in a seat.
//
// "Low Res Desktop" runs `xrandr --output HDMI-1 --mode 1920x1080`. There is no
// HDMI-1 in a headless container and no X server owning the output, so the
// entry cannot do anything except fail, and per-client resolution has made it
// pointless anyway. Named here so that seats built before Polyseat generated
// this file lose it on their next start rather than keeping it forever.
var stockApps = []string{"Low Res Desktop"}

// app is one entry. Only the fields Polyseat sets; everything Sunshine
// understands and Polyseat does not is preserved by keeping foreign entries as
// raw JSON rather than by round tripping them through this struct.
type app struct {
	Name      string   `json:"name"`
	Detached  []string `json:"detached,omitempty"`
	PrepCmd   []prep   `json:"prep-cmd,omitempty"`
	ImagePath string   `json:"image-path,omitempty"`

	// WorkingDir is where Sunshine starts the detached command. Left out, it
	// starts it in the directory of the command's own binary, which for
	// faugus-launcher is /usr/bin. Game.Dir says why that matters.
	WorkingDir string `json:"working-dir,omitempty"`

	// Polyseat marks the entries this file's generator owns.
	//
	// Without it there is no way to tell an entry Polyseat wrote last time from
	// one somebody added by hand, and the two need opposite treatment: ours
	// must disappear when whatever produced it is gone, theirs must survive.
	// Keeping unknown entries and generating from what is installed are
	// otherwise in direct conflict, which is how an uninstalled game stayed in
	// Moonlight's list forever. It stopped being generated, so it stopped being
	// recognised, so it was preserved as somebody's handiwork.
	//
	// Sunshine ignores keys it does not know.
	Polyseat bool `json:"polyseat"`
}

type prep struct {
	Do   string `json:"do"`
	Undo string `json:"undo,omitempty"`
}

type appList struct {
	Env  map[string]string `json:"env"`
	Apps []json.RawMessage `json:"apps"`
}

// WriteApps generates the seat's Sunshine app list.
//
// Called on every start rather than only while provisioning, because the whole
// point is that a launcher the player installed an hour ago shows up. Nothing
// in the seat tells the daemon that happened, so the list is rebuilt from what
// is actually installed each time the seat comes up.
//
// Entries Polyseat did not put there are kept exactly as they are. Sunshine's
// own web interface can add apps and somebody who used it should not find their
// work gone after a restart; the ones this function owns are replaced, and the
// stock entries that cannot work in a seat are dropped.
//
// Reports whether the file actually changed, which is what lets this be called
// on a timer without filling the seat's log with the same line every ten
// seconds. Writing the file is not the whole of the update, though it looked
// like it: Sunshine reads apps.json once, at startup, for the list it serves to
// clients, and only its web interface rereads it. Asking the wrong one of those
// two is how this was called measured when it was not. The caller tells
// Sunshine to reload when this reports a change.
func (p *Provisioner) WriteApps(ctx context.Context) ([]string, bool, error) {
	if p.uid == 0 {
		if err := p.readUID(ctx); err != nil {
			return nil, false, err
		}
	}

	found, err := p.installedLaunchers(ctx)
	if err != nil {
		return nil, false, err
	}

	games := p.installedGames(ctx)

	// Whatever artwork the seat has, turned into cards a client will show.
	// Sunshine only draws PNG, and everything is drawn as a portrait card, so
	// a JPEG cover is invisible and a square icon is stretched across the whole
	// card with the name hidden behind it.
	var items []artItem

	for _, l := range found {
		items = append(items, artItem{Key: l.Name, Source: l.image, Label: l.Name})
	}

	icons := p.sourceIcons(ctx)

	for _, g := range games {
		items = append(items, artItem{
			Key: g.Name, Source: g.Image, Label: g.Name, Steam: g.Steam,
			Fallback: icons[g.Source],
		})
	}

	// Assigned even when nothing came back, so that a raw source path is never
	// what reaches the app list. A missing card is a client drawing the name on
	// a plain background, which is fine; a JPEG cover is a card with nothing on
	// it at all, and a square icon is one stretched over the name.
	art := p.boxart(ctx, items)

	for i := range found {
		found[i].image = art[found[i].Name]
	}

	for i := range games {
		games[i].Image = art[games[i].Name]
	}

	// And the icons for the other menu. The seat's own launcher draws a grid
	// of square icons, where a portrait card is a sliver between them, so the
	// same game is asked for twice: a cover for the client and an icon here.
	gameArt := p.gameIcons(ctx, games)

	for i := range games {
		games[i].Icon = gameArt[games[i].Name]
	}

	// The same games in the seat's own launcher. Not part of the app list and
	// not worth failing it over, so a problem here is said out loud and the
	// list is written anyway.
	if err := p.writeGameEntries(ctx, games); err != nil {
		p.Log("! the games could not be added to the seat's own launcher: %v", err)
	}

	ours, names := polyseatApps(found, games)

	// A seat that has never been started has no file yet. Not an error: the
	// merge simply has nothing to preserve. Anything else that stops the read
	// is, because carrying on would write a list without the entries somebody
	// added by hand, on the strength of a read that merely failed this once.
	existing, err := p.readAppsFile(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("the current app list could not be read: %w", err)
	}

	list, kept, err := mergeApps(ours, existing)
	if err != nil {
		return nil, false, err
	}

	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return nil, false, err
	}

	data = append(data, '\n')

	// Nothing to do, which on a timer is almost every time.
	//
	// Compared by meaning rather than byte for byte. Sunshine rewrites this
	// file in an order of its own whenever anything is changed through its API,
	// and the daemon now asks it to do exactly that after every write, so a
	// byte comparison would find a difference every minute for ever and rewrite
	// the same list back at it.
	if sameAppList(data, existing) {
		return names, false, nil
	}

	if kept > 0 {
		p.Log("kept %d app entry/entries that were added by hand", kept)
	}

	// The script the entries start through, before the list that names it,
	// for the reason writeGameEntries places polyseat-capped: a daemon newer
	// than the seat would otherwise hand Sunshine games it cannot start until
	// somebody provisions the seat again. Only when the list changed, and a
	// daemon that writes entries naming it changes the list the first time.
	if err := p.Client.PushFile(p.name(), gamePath, asset("assets/game.sh"), 0o755, 0, 0); err != nil {
		return nil, false, err
	}

	// As the player, see dropScript: this is a path in their home, and the
	// file API as root would follow a link they put there.
	err = writeAsPlayer(ctx, p.Client, p.name(), AppsPath, bytes.NewReader(data))

	return names, err == nil, err
}

// appsLimit is the largest app list this will read. Sunshine's own, with every
// game on a large library in it, is tens of kilobytes.
const appsLimit = 4 << 20

// appsAbsent is what appsRead exits with when there is no file, which is the
// one failure to read that is not a failure.
const appsAbsent = 3

// appsRead prints the app list, or exits appsAbsent when there is none.
//
// As the player for the same reason the write is, and so that a link the player
// put at that name cannot show the daemon a file only root may read and have it
// merged into a list the player can read back. One byte past the limit is read
// so that a file too large is told apart from one exactly at it.
var appsRead = `[ -e "$1" ] || [ -L "$1" ] || exit ` + strconv.Itoa(appsAbsent) + `
exec head -c ` + strconv.Itoa(appsLimit+1) + ` -- "$1"
`

// readAppsFile reads the seat's app list, and answers nothing without an error
// when there is none yet.
//
// Standard output on its own rather than through look, which merges the two
// streams: a warning from sudo in front of the JSON would read as a corrupt
// file, and a corrupt file is one the merge keeps nothing of.
func (p *Provisioner) readAppsFile(ctx context.Context) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, scanPatience+15*time.Second)
	defer cancel()

	out := &cappedBuffer{limit: appsLimit + 1}
	complaint := &cappedBuffer{limit: 4096}

	code, err := p.Client.Exec(ctx, p.name(),
		asPlayerFor(scanPatience, "sh", "-c", appsRead, "sh", AppsPath),
		nil, out, complaint)

	return appsAnswer(out.String(), complaint.String(), code, err)
}

// appsAnswer turns what appsRead did into the file or a reason, apart from the
// exec so that the three outcomes can be tested without a seat.
func appsAnswer(out, complaint string, code int, err error) ([]byte, error) {
	switch {
	case err != nil:
		return nil, err
	case code == appsAbsent:
		return nil, nil
	case code != 0:
		return nil, fmt.Errorf("exit %d: %s", code, lastLines(complaint, 2))
	case len(out) > appsLimit:
		return nil, fmt.Errorf("it is over %d bytes, which no app list is", appsLimit)
	}

	return []byte(out), nil
}

// sameAppList reports whether two app lists say the same thing.
//
// Order does not count, neither between entries nor between the keys inside
// one, because Sunshine rewrites the file in its own arrangement and would
// otherwise look like a change on every pass. What does count is the set of
// entries and every field in them, so that a card, a command or a marker going
// missing is still a difference.
func sameAppList(a, b []byte) bool {
	left, ok := canonicalApps(a)
	if !ok {
		return false
	}

	right, ok := canonicalApps(b)
	if !ok {
		return false
	}

	return left == right
}

// canonicalApps reduces a list to one string that ignores arrangement.
func canonicalApps(data []byte) (string, bool) {
	var list struct {
		Env  map[string]string `json:"env"`
		Apps []json.RawMessage `json:"apps"`
	}

	if len(data) == 0 || json.Unmarshal(data, &list) != nil {
		return "", false
	}

	env, err := json.Marshal(list.Env)
	if err != nil {
		return "", false
	}

	entries := make([]string, 0, len(list.Apps))

	for _, raw := range list.Apps {
		// Through a map, because Go writes map keys in order and that is what
		// makes two spellings of the same entry compare equal.
		var entry map[string]any
		if json.Unmarshal(raw, &entry) != nil {
			return "", false
		}

		encoded, err := json.Marshal(entry)
		if err != nil {
			return "", false
		}

		entries = append(entries, string(encoded))
	}

	sort.Strings(entries)

	return string(env) + "\n" + strings.Join(entries, "\n"), true
}

// Picking Desktop should land on something to choose from. Anything else
// should not have a launcher sitting on top of it.
const (
	showLauncher = "/usr/local/bin/polyseat-launcher show"
	hideLauncher = "/usr/local/bin/polyseat-launcher hide"
)

// gamePath is where the seat keeps polyseat-game, which every entry Moonlight
// can quit starts through, and stopGame is what Sunshine runs when it is quit.
//
// An undo rather than anything the daemon does, because Sunshine runs an undo
// exactly when somebody quits and not when a client merely leaves: a stream
// that dropped must still find its game when it comes back. Sunshine also runs
// it when it is itself stopped, which only happens with the session going down
// around the game anyway.
const (
	gamePath = "/usr/local/bin/polyseat-game"
	stopGame = gamePath + " stop"
)

// startedBySteam reports whether launch only asks Steam to start something.
//
// What such a command starts belongs to the Steam in gamescope and not to the
// command, which has handed the request over and exited long before anybody
// quits. Containing it would contain nothing, and if Steam were not running it
// would contain the Steam it started, which quitting a game must not end.
func startedBySteam(launch string) bool {
	return strings.HasPrefix(launch, "steam ") || launch == "steam"
}

// Steam lives in gamescope on a workspace of its own, so picking one or the
// other in Moonlight is a switch between the two rather than a window being
// raised. sway.config assigns gamescope there and says why.
//
// Through a script rather than a shell line, and that is the same lesson
// polyseat-capped carries: Sunshine takes the command apart itself and never
// gives a shell the quotes to work with, so a `sh -c '...'` here arrives as
// words and does nothing at all. It did exactly that once.
const (
	toGamescope = workspacePath + " 2"
	toDesktop   = workspacePath + " 1"
)

// workspacePath is where the seat keeps the switch.
const workspacePath = "/usr/local/bin/polyseat-workspace"

// refreshBigPicture is how a player gets out of a Big Picture that cannot get
// out of itself.
//
// gamescope's Steam integration makes Steam believe it sits in a session, so Big
// Picture offers "switch to desktop". Steam answers that with
// CSteamOSManager_SwitchToDesktop_Request, and its own client carries the string
// "Method SwitchToDesktop() not implemented." - on anything that is not SteamOS
// the request is never answered and the interface waits on that screen for ever.
// It cost a seat restart to leave, until this.
//
// So the desktop entry closes Big Picture on the way out and the Steam entry
// opens it again. Picking Desktop and then Steam Big Picture in Moonlight is
// therefore the way back, which is the same pair of buttons somebody stuck on
// that screen would reach for anyway. Confirmed against a stuck one: the close
// still gets through, and what comes back is clean.
//
// Closed and opened again rather than just closed, and the difference is a
// black screen. Big Picture is gamescope's only window, so closing it and
// leaving it closed empties the workspace: the next player switches to nothing
// and then waits for Big Picture to be built. Refreshing it while they are on
// the desktop costs them nothing, because they are not looking at it.
const refreshBigPicture = "setsid " + steamScriptPath + " refresh"

// polyseatApps builds every entry Polyseat owns, and the names in order.
//
// A function of its arguments rather than part of the writer, because the one
// thing that has to hold for all of them is that they carry the marker, and
// that is only checkable if they can be built without a container. Setting it
// on the struct definition and forgetting it here is exactly what happened
// once: every entry went out with "polyseat": false, so the file looked to the
// next merge like one nobody had generated.
func polyseatApps(launchers []installed, games []Game) ([]app, []string) {
	ours := []app{
		{
			Name: "Desktop",
			// The switch goes first, and that is not tidiness. Sunshine runs
			// these in order while the stream is already running, so whatever
			// comes before it is time the player spends looking at the wrong
			// workspace. Three to five seconds of somebody else's desktop,
			// reported from a television.
			PrepCmd: []prep{{Do: toDesktop}, {Do: showLauncher}},
			// Not a prep command: it takes seconds and a prep command holds the
			// stream up while it runs.
			Detached:  []string{refreshBigPicture},
			ImagePath: "desktop.png",
			Polyseat:  true,
		},
		{
			Name: "Steam Big Picture",
			// Steam runs in gamescope from the moment the session starts, so
			// this switches to the workspace it is on and asks it for Big
			// Picture. What used to stand here was polyseat-bigpicture, which
			// fought Steam's window into fullscreen and corrected the one
			// scaling question Steam asks; inside gamescope neither is needed,
			// because gamescope hands Steam a screen of exactly the right
			// size. That script has been deleted, and what it knew is written
			// down in docs/architecture.md.
			//
			// The undo closes Big Picture again, see closeBigPicture for the
			// screen that made that necessary.
			// Through polyseat-steam rather than straight to Steam, and that
			// distinction is the whole of a morning. `steam
			// steam://open/bigpicture` does not only open Big Picture: with no
			// Steam running it starts one, outside gamescope, which is the
			// single arrangement where the in-game overlay does not work. The
			// script makes sure the pair is up first and only then asks.
			//
			// This is the one entry that asks for the window. The session
			// starts Steam silently and leaves it that way, because an open Big
			// Picture holds 218 MB of video memory in a seat nobody is sitting
			// at; building it here took 522, 616 and 607 milliseconds in three
			// measurements, because Steam itself has been warm since the seat
			// started. The script waits until sway can see the window rather
			// than assuming the request arrived.
			Detached: []string{"setsid " + steamScriptPath + " bigpicture"},
			PrepCmd: []prep{
				// The switch first, for the same reason as above: everything
				// before it is time spent looking at the desktop instead of at
				// Steam.
				{Do: toGamescope, Undo: toDesktop},

				// Nothing is undone when the stream ends, and that was asked
				// and answered rather than left alone.
				//
				// An open Big Picture holds 218 MB of video memory, so giving
				// it back at the end of a stream looks obvious. It cannot be
				// done by closing the window. Measured in seat vince on
				// 2026-09-22: `steam steam://close/bigpicture` leaves Steam
				// showing its desktop window and frees nothing; closing that
				// window the way a window manager does empties the screen but
				// the renderer keeps its surface, 221 MB of it; and
				// SteamClient.UI.ExitBigPictureMode, through Steam's debugging
				// port, does free it and leaves a Steam that will not open Big
				// Picture again.
				//
				// What is left is restarting Steam, which is half a minute and
				// what picking Desktop already does. Somebody who wants the
				// memory back picks Desktop; a stream that merely ended does
				// not decide that for them.
				{Do: hideLauncher},
			},
			ImagePath: "steam.png",
			Polyseat:  true,
		},
	}

	names := []string{"Desktop", "Steam Big Picture"}
	taken := map[string]bool{"desktop": true, "steam big picture": true}

	add := func(name, launch, image, dir string) {
		// A game called Desktop, or one whose name matches a launcher, would
		// otherwise put two entries with the same name in Moonlight and make
		// which of them runs a matter of luck.
		key := strings.ToLower(strings.TrimSpace(name))
		if key == "" || taken[key] {
			return
		}

		taken[key] = true

		// A Steam game started this way is started by the Steam that runs
		// inside gamescope, so it appears there. A Lutris or flatpak title has
		// no such parent and stays on the desktop, which is why the switch is
		// part of the launcher's entry and not of this one.
		entry := app{
			Name:       name,
			Detached:   []string{"setsid " + launch},
			PrepCmd:    []prep{{Do: hideLauncher}},
			ImagePath:  image,
			WorkingDir: dir,
			Polyseat:   true,
		}

		// Quitting it in Moonlight ends it. Everything but Steam's own games,
		// which Steam starts and Steam ends; polyseat-game says why the rest
		// needs a scope of its own for that.
		if !startedBySteam(launch) {
			entry.Detached = []string{"setsid " + gamePath + " run " + launch}
			entry.PrepCmd[0].Undo = stopGame
		}

		ours = append(ours, entry)

		names = append(names, name)
	}

	for _, l := range launchers {
		add(l.Name, l.command, l.image, "")
	}

	// The games themselves, so that a client with a controller can start one
	// without first starting a launcher and steering through it.
	for _, g := range games {
		add(g.Name, g.Launch, g.Image, g.Dir)
	}

	return ours, names
}

// mergeApps puts Polyseat's entries first and keeps anything else that the
// existing file had and that Polyseat did not write, reporting how many of
// those survived.
//
// The second half of that sentence is what took two attempts. Keeping every
// entry it did not recognise looked like politeness towards somebody who had
// added an app through Sunshine's own interface, and it quietly made removal
// impossible: an uninstalled game stops being generated, so it stops being
// recognised, so it was preserved as somebody's handiwork and stayed in
// Moonlight's list forever. Ours are marked now, so the two cases can be told
// apart instead of guessed at.
//
// Takes the old file as bytes rather than reading it, so that both halves can
// be tested without a container to put an app entry in. Both failure modes are
// silent: one is work gone after a restart, the other is a menu entry that
// starts nothing.
func mergeApps(ours []app, existing []byte) (appList, int, error) {
	list := appList{
		// Flatpak puts the wrappers for exported applications in
		// .local/share/flatpak/exports/bin, which is not on PATH for a process
		// started by a user unit. Without this an app entry for a launcher the
		// player installed would be in the list and fail to start.
		Env: map[string]string{
			"PATH": "$(PATH):$(HOME)/.local/bin:$(HOME)/.local/share/flatpak/exports/bin",

			// The framerate cap, applied to everything Sunshine starts and to
			// everything those start in turn, which is how a game two levels
			// down inside Steam gets it without Steam knowing.
			//
			// Sunshine applies this block to the applications it launches and
			// not to itself, which is the reason it is here rather than in the
			// session: MangoHud loaded into Sunshine would be limiting the
			// encoder, and loaded into sway it would be limiting the desktop.
			//
			// Two mechanisms because MangoHud has two. The variable enables its
			// Vulkan layer, which is the path that survives into Proton and
			// into a flatpak sandbox. The preloaded shim is what OpenGL needs,
			// which is still most emulators. $LIB is expanded by the dynamic
			// linker, not by a shell, so a 32 bit process picks up the 32 bit
			// build of the same library.
			"MANGOHUD":   "1",
			"LD_PRELOAD": mangoHudPreload,
		},
	}

	replaced := map[string]bool{}

	for _, a := range ours {
		raw, err := json.Marshal(a)
		if err != nil {
			return list, 0, err
		}

		list.Apps = append(list.Apps, raw)
		replaced[a.Name] = true
	}

	for _, name := range stockApps {
		replaced[name] = true
	}

	// A seat whose file is missing or corrupt should still end up with a
	// working list rather than with no app list at all. Neither is worth
	// failing a start over.
	var old appList
	if len(existing) == 0 || json.Unmarshal(existing, &old) != nil {
		return list, 0, nil
	}

	type head struct {
		Name     string `json:"name"`
		Polyseat bool   `json:"polyseat"`
	}

	heads := make([]head, 0, len(old.Apps))
	marked := false

	for _, raw := range old.Apps {
		var h head
		if err := json.Unmarshal(raw, &h); err != nil {
			h = head{}
		}

		heads = append(heads, h)

		if h.Polyseat {
			marked = true
		}
	}

	// A file written before the marker existed cannot be read entry by entry:
	// nothing in it says who put what there, and the entries Polyseat had
	// generated look exactly like somebody's own. Converging it once, by
	// keeping nothing, is the only reading that does not leave stale entries
	// behind forever. It happens at most once per seat, because everything
	// written from here on is marked.
	if !marked && len(old.Apps) > 0 {
		return list, 0, nil
	}

	kept := 0

	for i, raw := range old.Apps {
		h := heads[i]

		if h.Name == "" || h.Polyseat || replaced[h.Name] {
			continue
		}

		list.Apps = append(list.Apps, raw)
		kept++
	}

	return list, kept, nil
}

// installed is a launcher that is really there, with the command that starts it
// and the icon to show for it.
type installed struct {
	Name    string
	command string
	image   string
}

// iconScan finds the icon a desktop entry names, as a file Sunshine can read.
//
// Games arrive with artwork of their own, from Steam's cache or Lutris's, and
// a launcher had nothing, so Moonlight drew it as an unlabelled grey box next
// to titles that had covers. What a launcher does have is a desktop entry, and
// that names an icon rather than pointing at one, so the name has to be
// resolved against the icon themes: hicolor for anything installed, plus the
// flatpak export directory for anything the player installed themselves.
//
// Largest first, because this is scaled up into box art on a television rather
// than drawn at sixteen pixels in a menu. PNG only: Sunshine hands the file to
// a client that will not render SVG.
const iconScan = `
import glob, json, os, re, sys

home = "/home/player"
roots = [
    home + "/.local/share/flatpak/exports/share",
    "/var/lib/flatpak/exports/share",
    home + "/.local/share",
    "/usr/local/share",
    "/usr/share",
]
sizes = ["512x512", "384x384", "256x256", "192x192", "128x128", "96x96", "64x64"]

def icon_file(name):
    if not name:
        return ""
    if os.path.isabs(name) and os.path.exists(name):
        return name
    for root in roots:
        for size in sizes:
            p = os.path.join(root, "icons/hicolor", size, "apps", name + ".png")
            if os.path.exists(p):
                return p
        p = os.path.join(root, "pixmaps", name + ".png")
        if os.path.exists(p):
            return p
    return ""

def icon_of(*candidates):
    """The Icon= of the first desktop entry that names one, then that file."""
    for want in candidates:
        for root in roots:
            for path in glob.glob(os.path.join(root, "applications", want + ".desktop")):
                try:
                    text = open(path, encoding="utf-8", errors="replace").read()
                except OSError:
                    continue
                m = re.search(r"^Icon=(.+)$", text, re.MULTILINE)
                if m:
                    found = icon_file(m.group(1).strip())
                    if found:
                        return found
    return ""

out = {}
for want in json.loads(sys.argv[1]):
    # A flatpak's entry is named after its application id; a package's is
    # usually named after its binary, sometimes after a reverse DNS name.
    out[want["key"]] = icon_of(*want["names"])

print(json.dumps(out))
`

// scanPatience is how long one look into a seat may take before the seat ends
// it.
//
// Every scan behind the app list reads files the player owns: Steam's
// manifests, Lutris's configuration, desktop entries, the contents of
// ~/Applications. Any of them can be made a FIFO, and a read of a FIFO nobody
// writes to never returns. These run from the sweep, which visits every seat in
// turn, so one scan that never returned used to stop the daemon noticing
// anything about any seat, for good. A minute is several times what the
// slowest of them has been seen to take, which is Lutris starting GTK to print
// a list.
const scanPatience = time.Minute

// scanLimit is the most one look may answer with.
//
// The answers are lists of games and paths, a few kilobytes on a seat with a
// large library. What is printed is also the player's to decide, so without a
// bound this would be a way to make the daemon hold as much memory as a seat
// cares to send it.
const scanLimit = 16 << 20

// asPlayerFor is the argv for a scan that runs as the player and is ended by
// the seat itself when it overstays.
//
// Inside the seat and not only here, because a deadline on this side only
// stops the daemon waiting: Incus does not end a command whose caller has gone
// away, so the scan would sit in the seat on its FIFO and the next minute would
// add another. timeout runs as the player, below sudo, so what it kills is the
// player's own process group and nothing that sudo would have to pass a signal
// on to.
func asPlayerFor(limit time.Duration, argv ...string) []string {
	return append([]string{
		"sudo", "-u", Player, "env", "HOME=/home/" + Player,
		"timeout", "-k", "5", strconv.Itoa(int(limit / time.Second)),
	}, argv...)
}

// pythonScan is a Python scan run as the player, isolated from the player.
//
// -I because the scan runs as the player with the player's HOME, and Python
// imports from there by default: usercustomize.py, and any .pth file, in
// ~/.local/lib/python3.*/site-packages are run before the first line of the
// scan. That is no more than the player can already do as themselves, but it
// let them decide what the daemon was told and when it was told it. -I leaves
// out the user's site directory and every PYTHON* variable, and keeps the
// system's site-packages, which the scans do not need and which the player
// cannot write.
func pythonScan(limit time.Duration, script string, args ...string) []string {
	return asPlayerFor(limit, append([]string{"python3", "-I", "-c", script}, args...)...)
}

// look runs one scan inside a seat and answers what it printed.
//
// The daemon's own deadline sits a little beyond the seat's, so that the seat
// ending the scan is the ordinary way out and this one is only for an exec that
// hangs on the Incus side.
func look(ctx context.Context, client *incusx.Client, seat string, limit time.Duration, argv ...string) (string, int, error) {
	ctx, cancel := context.WithTimeout(ctx, limit+15*time.Second)
	defer cancel()

	out := &cappedBuffer{limit: scanLimit}

	code, err := client.Exec(ctx, seat, argv, nil, out, out)
	if err != nil {
		return "", code, err
	}

	if out.over() {
		return "", code, fmt.Errorf("the seat answered with more than %d bytes, which no scan here produces", scanLimit)
	}

	return out.String(), code, nil
}

// cappedBuffer collects output up to a limit and remembers going past it.
//
// It keeps reading after the limit rather than failing the write. A writer
// that fails makes the Incus client stop reading its end of the stream, and the
// command in the seat then blocks on a full pipe instead of finishing, which is
// the hang this exists to prevent in another shape.
type cappedBuffer struct {
	mu    sync.Mutex
	buf   bytes.Buffer
	limit int
	past  bool
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if room := b.limit - b.buf.Len(); room < len(p) {
		b.past = true

		if room > 0 {
			b.buf.Write(p[:room])
		}

		return len(p), nil
	}

	return b.buf.Write(p)
}

func (b *cappedBuffer) over() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.past
}

func (b *cappedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buf.String()
}

// installedLaunchers asks the seat what it has.
//
// One call rather than one per launcher: this runs on every seat start, and an
// `incus exec` per candidate turns a fixed cost into a growing one for no gain.
func (p *Provisioner) installedLaunchers(ctx context.Context) ([]installed, error) {
	var binaries []string
	for _, l := range launchers {
		if l.Binary != "" {
			binaries = append(binaries, l.Binary)
		}
	}

	script := `for b in ` + strings.Join(binaries, " ") + `; do
    command -v "$b" >/dev/null 2>&1 && echo "bin:$b"
done
flatpak list --app --columns=application 2>/dev/null | while read -r id; do
    [ -n "$id" ] && echo "flatpak:$id"
done
exit 0`

	// As the player with HOME set, because a flatpak installed into the user
	// installation is invisible to root: `flatpak list` as root reports the
	// system installation, which in a seat is empty.
	out, _, err := look(ctx, p.Client, p.name(), scanPatience,
		asPlayerFor(scanPatience, "sh", "-c", script)...)
	if err != nil {
		return nil, err
	}

	haveBin := map[string]bool{}
	haveFlatpak := map[string]bool{}

	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)

		if id, ok := strings.CutPrefix(line, "bin:"); ok {
			haveBin[id] = true
		}

		if id, ok := strings.CutPrefix(line, "flatpak:"); ok {
			haveFlatpak[id] = true
		}
	}

	var found []installed

	var want []wanted

	for _, l := range launchers {
		switch {
		// A native package wins over a flatpak of the same thing. Both work,
		// but the native one is the one whose files the seat already shares
		// through the library, and running it does not go through a sandbox
		// that would have to be given access to the library mount separately.
		case l.Binary != "" && haveBin[l.Binary]:
			found = append(found, installed{Name: l.Name, command: l.Binary})
		case l.Flatpak != "" && haveFlatpak[l.Flatpak]:
			found = append(found, installed{
				Name:    l.Name,
				command: fmt.Sprintf("flatpak run %s", l.Flatpak),
			})
		default:
			continue
		}

		names := []string{}
		if l.Flatpak != "" {
			names = append(names, l.Flatpak)
		}

		if l.Binary != "" {
			names = append(names, l.Binary)
		}

		want = append(want, wanted{Key: l.Name, Names: names})
	}

	if icons := p.launcherIcons(ctx, want); icons != nil {
		for i := range found {
			found[i].image = icons[found[i].Name]
		}
	}

	sort.Slice(found, func(i, j int) bool { return found[i].Name < found[j].Name })

	return found, nil
}

// wanted is one icon to look for: what to call the answer, and the desktop
// entry names that might carry it.
//
// Both spellings per program, because a package and a flatpak of the same one
// do not agree: net.lutris.Lutris against lutris.
type wanted struct {
	Key   string   `json:"key"`
	Names []string `json:"names"`
}

// sourceIcons finds the icon of each launcher a game can come from.
//
// For a game with no artwork anywhere, which does happen: the title that
// prompted this has nothing published at all, so both content networks answer
// 404 for every size Steam knows. A card saying only the name tells you less
// than the row it sits in, where every neighbour shows a picture. Its
// launcher's icon at least says where the game comes from, and it makes the
// card look like the Lutris and Heroic ones rather than like a gap.
func (p *Provisioner) sourceIcons(ctx context.Context) map[string]string {
	return p.launcherIcons(ctx, []wanted{
		{Key: "steam", Names: []string{"steam"}},
		{Key: "lutris", Names: []string{"net.lutris.Lutris", "lutris"}},
		{Key: faugusSource, Names: []string{"io.github.Faugus.faugus-launcher", "faugus-launcher"}},
		{Key: heroicSource, Names: []string{"com.heroicgameslauncher.hgl", "heroic"}},
	})
}

// launcherIcons resolves an icon file for each launcher, keyed by its name.
//
// Best effort throughout. A launcher with no icon is a launcher Moonlight
// draws plainly, which is how it was before and is not worth failing a seat's
// start over.
func (p *Provisioner) launcherIcons(ctx context.Context, want any) map[string]string {
	query, err := json.Marshal(want)
	if err != nil {
		return nil
	}

	out, code, err := look(ctx, p.Client, p.name(), scanPatience,
		pythonScan(scanPatience, iconScan, string(query))...)
	if err != nil || code != 0 {
		return nil
	}

	icons := map[string]string{}
	if json.Unmarshal([]byte(strings.TrimSpace(out)), &icons) != nil {
		return nil
	}

	return icons
}

// artItem is one card to make: what to call it, and what to make it from.
type artItem struct {
	Key    string `json:"key"`
	Source string `json:"source"`
	Label  string `json:"label"`

	// Steam is the application id, when there is one, so that a cover can be
	// fetched for a game this seat has never displayed in Steam and therefore
	// has no cached artwork for.
	Steam string `json:"steam,omitempty"`

	// Fallback is the icon to fall back on when a title has no artwork at all,
	// which is its launcher's own.
	Fallback string `json:"fallback,omitempty"`
}

// boxart builds the cards and returns the file for each key.
//
// Best effort, like the icons: an entry with no card is an entry a client draws
// as its name on a plain background, which is how it was before and is not
// worth failing a seat's start over.
// entryDir is where a seat's own application launcher looks.
const entryDir = "/home/" + Player + "/.local/share/applications"

// entryPrefix marks the entries this writes, so that removing the ones for
// games that are gone cannot touch anything else in that directory.
const entryPrefix = "polyseat-game-"

// writeGameEntries puts the installed games into the seat's own launcher.
//
// Moonlight's list and the launcher inside the seat are two different menus and
// only the first had the games in it. The second is what somebody sees once
// they are streaming the desktop, and it was showing Steam, Firefox, Lutris and
// a file manager while the games it could start were nowhere: Steam writes a
// desktop entry for a game only when somebody asks it for a shortcut, and
// nobody had.
//
// Written from the same scan and with the same artwork as the app list, so the
// two menus cannot disagree about what is installed.
//
// The file is named after its own contents, which is what keeps this cheap. It
// runs on the same minute timer as the app list, and in the steady state that
// is one directory listing and nothing else: a file that is there is a file
// that is current, and a game whose name or artwork changed writes a new one
// and takes the old one away.
func (p *Provisioner) writeGameEntries(ctx context.Context, games []Game) error {
	// What the seat can already start without any help from here. Steam and
	// Lutris both offer to make a shortcut for a game, and somebody who took
	// them up on it should get one entry rather than two: this launcher lists
	// every desktop entry it finds, and ours is a different file, so nothing
	// downstream would have merged them. Ours is the one that stands down,
	// because theirs is the one they asked for.
	want := wantedEntries(games, p.foreignEntries(ctx))

	// As the player, like the writes and the removals below: the directory is
	// theirs, and root listing it would follow a link they put there.
	out, _, err := look(ctx, p.Client, p.name(), scanPatience, asPlayerFor(scanPatience, "sh", "-c",
		"ls -1 "+entryDir+"/"+entryPrefix+"*.desktop 2>/dev/null")...)
	if err != nil {
		return err
	}

	have := map[string]bool{}

	for _, line := range strings.Split(out, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			have[line] = true
		}
	}

	// The script every entry starts through, placed before the first entry that
	// names it.
	//
	// Provisioning places it too, and that is not enough on its own: this runs
	// on the minute timer of a daemon that may be newer than the seat, so a
	// daemon update would otherwise rewrite every game entry to name a file the
	// seat does not have until somebody provisions it again, and every game in
	// the launcher would stop starting in between. Only when something is
	// written, so the steady state stays one directory listing.
	placed := false

	for path, body := range want {
		if have[path] {
			continue
		}

		if !placed {
			if err := p.Client.PushFile(p.name(), cappedPath, asset("assets/capped.sh"), 0o755, 0, 0); err != nil {
				return err
			}

			placed = true
		}

		// Through dropScript and not the file API, which writes as root and
		// follows a link the player stood at this name. See dropScript.
		if err := writeAsPlayer(ctx, p.Client, p.name(), path, bytes.NewReader(body)); err != nil {
			return err
		}
	}

	for path := range have {
		if _, keep := want[path]; keep {
			continue
		}

		if _, _, err := look(ctx, p.Client, p.name(), scanPatience,
			asPlayerFor(scanPatience, "rm", "-f", "--", path)...); err != nil {
			return err
		}
	}

	return nil
}

// wantedEntries is the entries to write for these games, by path, given the
// commands of the entries the seat already has.
func wantedEntries(games []Game, execs string) map[string][]byte {
	want := map[string][]byte{}

	for _, g := range games {
		if strings.TrimSpace(g.Name) == "" || strings.TrimSpace(g.Launch) == "" {
			continue
		}

		// It came from an entry, so it is in the launcher already. Compared
		// here rather than left to alreadyListed, which only looks at the last
		// word, and a ROM's path with a space in it does not end in one.
		if g.Source == desktopSource {
			continue
		}

		if alreadyListed(execs, g.Launch) {
			continue
		}

		body := desktopEntry(g)
		sum := sha1.Sum(body)

		want[fmt.Sprintf("%s/%s%x.desktop", entryDir, entryPrefix, sum[:8])] = body
	}

	return want
}

// foreignEntries collects the commands of every desktop entry in the seat that
// this did not write.
//
// Best effort: when it cannot be read the answer is that there are none, which
// means an entry is written that may duplicate one. A missing entry is worse
// than a repeated one, because a repeated one is visible and a missing one is
// somebody concluding the game is not installed.
func (p *Provisioner) foreignEntries(ctx context.Context) string {
	dirs := []string{
		"/usr/share/applications",
		entryDir,
		"/home/" + Player + "/.local/share/flatpak/exports/share/applications",
		"/var/lib/flatpak/exports/share/applications",
	}

	// As the player, because two of those directories are theirs and nothing
	// in any of them needs root to read.
	out, code, err := look(ctx, p.Client, p.name(), scanPatience,
		asPlayerFor(scanPatience, "sh", "-c", foreignScan(dirs))...)
	if err != nil || code > 1 {
		return ""
	}

	return out
}

// foreignScan is the command behind foreignEntries.
//
// -D skip is what makes it safe to run over a directory the player writes to.
// Without it a FIFO called anything.desktop is handed to grep, which opens it
// and waits for a writer that never comes, and the sweep that asked waited with
// it. With it grep opens every file non-blocking and looks at what it got
// before reading, which answers for a symlink to a FIFO as well, and for one
// swapped in after find has passed. A -type f on find was the other way and
// was not taken: it asks before grep opens the file, so the swap gets through,
// and the flatpak exports are symlinks that it would have dropped.
func foreignScan(dirs []string) string {
	return "find " + strings.Join(dirs, " ") + " -maxdepth 1 -name '*.desktop' " +
		"! -name '" + entryPrefix + "*' " +
		"-exec grep -h -D skip '^Exec=' {} + 2>/dev/null"
}

// alreadyListed reports whether one of those commands starts the same game.
//
// Compared on what identifies the game rather than on its name, because the two
// entries are written by different hands: Steam's shortcut is called whatever
// Steam calls the title and ours is called whatever the manifest says, and
// those differ often enough. What cannot differ is the thing being started.
//
// Against the last word of each command rather than anywhere in the text, for
// two reasons a substring got wrong. A longer id starts with a shorter one, so a
// shortcut to game 23 hid game 2. And an emulator names itself in every shortcut
// it writes for a game, with the game after it, so one Pokémon shortcut took
// Eden's own entry out of the launcher while it stayed in Moonlight. The word
// after the target is what makes that a different thing to start.
//
// Faugus's shortcut names the game by an id with nothing around it, which is
// too wordlike for that test, so it is compared on the whole of what it says:
// Faugus, and that game.
func alreadyListed(execs, launch string) bool {
	if id, ok := faugusLaunchID(launch); ok {
		for _, line := range strings.Split(execs, "\n") {
			if other, ok := faugusLaunchID(strings.TrimPrefix(strings.TrimSpace(line), "Exec=")); ok && other == id {
				return true
			}
		}

		return false
	}

	target := launchTarget(launch)
	if target == "" {
		return false
	}

	for _, line := range strings.Split(execs, "\n") {
		if startsTarget(strings.TrimPrefix(strings.TrimSpace(line), "Exec="), target) {
			return true
		}
	}

	return false
}

// startsTarget reports whether an Exec value ends in target, leaving out the
// field codes a launcher fills in when it is handed a file, which say nothing
// about what the entry itself starts.
func startsTarget(command, target string) bool {
	fields := strings.Fields(command)

	for len(fields) > 0 {
		last := fields[len(fields)-1]

		if len(last) == 2 && last[0] == '%' {
			fields = fields[:len(fields)-1]

			continue
		}

		return strings.Trim(last, `"'`) == target
	}

	return false
}

// faugusLaunchID is the game a command has Faugus start, from either way of
// writing it: ours, faugus-launcher --game <id>, or the shortcut Faugus writes
// itself, which names the binary by its path.
func faugusLaunchID(command string) (string, bool) {
	fields := strings.Fields(command)

	for len(fields) > 0 && len(fields[len(fields)-1]) == 2 && fields[len(fields)-1][0] == '%' {
		fields = fields[:len(fields)-1]
	}

	n := len(fields)
	if n < 3 || filepath.Base(strings.Trim(fields[0], `"'`)) != "faugus-launcher" || fields[n-2] != "--game" {
		return "", false
	}

	id := strings.Trim(fields[n-1], `"'`)

	return id, id != ""
}

// launchTarget is the part of a launch command that names the game: the URI for
// Steam and Lutris, or the path for anything that turns out to be started
// directly. Nothing short or wordlike, which would match by accident.
func launchTarget(launch string) string {
	fields := strings.Fields(launch)
	if len(fields) == 0 {
		return ""
	}

	last := fields[len(fields)-1]

	if len(last) < 6 || !strings.ContainsAny(last, ":/") {
		return ""
	}

	return last
}

// mangoHudPreload is the OpenGL half of the framerate cap.
//
// $LIB is expanded by the dynamic linker rather than by a shell, so a 32 bit
// process picks up the 32 bit build of the same library. Named here because it
// is set in two places that cannot share one: Sunshine's environment block, for
// what a client picks, and polyseat-capped, which each game's own launcher entry
// starts through, for what somebody picks on the desktop. The desktop itself deliberately has neither, because
// MangoHud's shim kills applications that are not games. See polyseat-launcher.
//
// The shim is Polyseat's own build, from stepMangoHudShim, because the
// distribution's and Steam's overlay hang every game Steam starts when both are
// preloaded. Its directory has a link to the distribution's
// libMangoHud_opengl.so, which is where the shim looks for it.
const mangoHudPreload = "/usr/$LIB/polyseat/mangohud/libMangoHud_shim.so"

// cappedPath is where the seat keeps polyseat-capped, which every game entry
// starts through. The value of mangoHudPreload is written out in that script as
// well, and a test holds the two to each other.
const cappedPath = "/usr/local/bin/polyseat-capped"

// desktopEntry renders one game as a launcher entry.
func desktopEntry(g Game) []byte {
	var b strings.Builder

	b.WriteString("[Desktop Entry]\n")
	b.WriteString("Type=Application\n")
	b.WriteString("Name=" + oneLine(g.Name) + "\n")

	// The cap travels with the game rather than with the desktop it was started
	// from. Through polyseat-capped rather than an env line, because the
	// preload contains $LIB for the linker and the launcher runs Exec through
	// `env -S`, which refuses a dollar sign it cannot expand and starts nothing.
	//
	// A game that has to start in its own folder gets there through
	// polyseat-capped -C. nwg-drawer has no Path= key: it starts every entry in
	// its own directory. And not quoted, because the drawer strips every quote
	// from the line before env -S splits it at the spaces: v0.50.1 wrote
	// env -C "DIR", and every game in a folder with a space started nothing.
	// capped.sh says how the folder is written instead. writeGameEntries
	// pushes the script before any entry it writes, so a seat that has only
	// the old one gets this one with the first entry that needs it.
	launch := oneLine(g.Launch)
	if g.Dir != "" {
		launch = "-C " + cappedDir(oneLine(g.Dir)) + " " + launch
	}

	b.WriteString("Exec=" + cappedPath + " " + launch + "\n")

	// The game's own icon, and the card drawn for Moonlight only when there is
	// no icon to be had.
	//
	// They are different pictures for different menus. This launcher draws a
	// grid of square icons at a fixed size, and a portrait card put through
	// that comes out as a tall sliver between the square icons of Firefox and
	// Steam. It was inconsistent with itself, too: a game somebody had asked
	// Steam for a shortcut for wore a proper icon there, because that entry is
	// Steam's rather than one of ours.
	//
	// A card is still better than nothing, which is what a launcher entry with
	// no icon at all is drawn as.
	icon := g.Icon
	if icon == "" {
		icon = g.Image
	}

	if icon != "" {
		b.WriteString("Icon=" + oneLine(icon) + "\n")
	}

	b.WriteString("Categories=Game;\n")
	b.WriteString("StartupNotify=false\n")

	// So that anything reading this directory later can tell whose it is.
	b.WriteString("X-Polyseat=game\n")

	return []byte(b.String())
}

// oneLine makes a value safe to put in a desktop entry.
//
// A key runs to the end of the line, so a newline anywhere in a value does not
// truncate the value, it invents a key. Game names come from somebody else's
// manifest, so they are not assumed to be well behaved.
func oneLine(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r < ' ' {
			return -1
		}

		return r
	}, strings.TrimSpace(s))
}

// cappedDir writes a folder the way polyseat-capped -C reads it: every byte
// outside a small plain set as @ and three octal digits. Bytewise, so a name in
// any script survives, and with nothing in it that nwg-drawer, env -S or the
// desktop entry format would act on. capped.sh has the reason.
func cappedDir(dir string) string {
	var b strings.Builder

	for i := 0; i < len(dir); i++ {
		c := dir[i]

		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9',
			strings.IndexByte("/._,:+-", c) >= 0:
			b.WriteByte(c)
		default:
			fmt.Fprintf(&b, "@%03o", c)
		}
	}

	return b.String()
}

// iconItem is one icon to find: what to call the answer, and everything known
// about the game that might lead to one.
type iconItem struct {
	Key   string `json:"key"`
	Steam string `json:"steam,omitempty"`

	// Lutris is the slug it knows a game by, which is what it names that
	// game's icon after in the icon theme.
	Lutris string `json:"lutris,omitempty"`

	// Icon is a file already known to be an icon rather than a cover, which is
	// what an AppImage arrives with: the scan pulls the real icon out of the
	// file itself, so there is nothing left to look up.
	Icon string `json:"icon,omitempty"`
}

// gameIcons finds the icon each game wears in the seat's own launcher.
//
// Best effort, like the artwork: a game with no icon keeps its card, which is
// how it was before and is not worth failing a seat's start over. A seat older
// than this daemon has no polyseat-icons in it at all and answers nothing,
// which is the same case.
func (p *Provisioner) gameIcons(ctx context.Context, games []Game) map[string]string {
	var items []iconItem

	for _, g := range games {
		item := iconItem{Key: g.Name, Steam: g.Steam, Lutris: g.Slug}

		// An AppImage carries its own icon and the scan has already extracted
		// it, so Image is the icon rather than a cover for that one source.
		if g.Source == "appimage" {
			item.Icon = g.Image
		}

		if item.Steam == "" && item.Lutris == "" && item.Icon == "" {
			continue
		}

		items = append(items, item)
	}

	if len(items) == 0 {
		return nil
	}

	return p.askSeatHelper(ctx, "polyseat-icons", items)
}

func (p *Provisioner) boxart(ctx context.Context, items []artItem) map[string]string {
	if len(items) == 0 {
		return nil
	}

	return p.askSeatHelper(ctx, "polyseat-boxart", items)
}

// seatHelperArgMax is how long a list may be and still go on the command line
// as well. See askSeatHelper.
const seatHelperArgMax = 64 << 10

// askSeatHelper hands one of the seat's picture helpers a list and reads back
// the map of pictures it found.
//
// **The list goes on standard input.** It used to be the helper's one
// argument, and the kernel refuses to start a command with any single argument
// over 128 KiB. A list of every game in a seat reaches that with a large
// library, and then neither helper ran at all and every game lost its picture,
// with nothing said anywhere: the failure was thrown away here. A short list
// still goes on the command line as well, because a seat built before this
// reads it only from there, and a daemon updated ahead of its seats should
// not take their pictures away until they are rebuilt.
//
// A failure is said out loud now rather than read as "no pictures". It stays
// best effort all the same, because a picture is not worth failing a seat's
// app list over. The one failure that is not said is a helper that is not
// there, which is a seat older than the helper and is expected.
func (p *Provisioner) askSeatHelper(ctx context.Context, name string, items any) map[string]string {
	query, err := json.Marshal(items)
	if err != nil {
		return nil
	}

	out, errOut, code, err := p.Client.TryInput(ctx, p.name(), query, seatHelperArgv(name, query)...)

	switch {
	case err != nil:
		p.Log("! %s could not be run: %v", name, err)

		return nil
	case code == 127:
		return nil
	case code != 0:
		p.Log("! %s failed with status %d: %s", name, code, lastLine(errOut))

		return nil
	}

	found := map[string]string{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &found); err != nil {
		p.Log("! %s answered with something that is not a list of pictures: %v", name, err)

		return nil
	}

	return found
}

// seatHelperArgv is the command that runs a picture helper as the player, with
// the list on the command line as well while it is short enough to be allowed
// there.
func seatHelperArgv(name string, query []byte) []string {
	argv := []string{"sudo", "-u", Player, "env", "HOME=/home/" + Player, "/usr/local/bin/" + name}

	if len(query) <= seatHelperArgMax {
		argv = append(argv, string(query))
	}

	return argv
}
