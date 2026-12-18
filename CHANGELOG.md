# Changelog

A version is a git tag, and the daemon is stamped with the tag it was built
from. `polyseatd -version`, the line at the bottom of the web interface and the
first line in the journal all answer with the same string, so there is never a
question of which build is running.

Versions are `MAJOR.MINOR.PATCH`. Before 1.0 the minor number carries anything
that changes behaviour, including changes that need seats to be built again.
When that happens it is written here, because it is the one kind of update that
costs a few minutes per seat rather than a restart.

## 0.55.1

**Seats on NVIDIA hosts other than Arch get Vulkan.** Provisioning copied the
host's Vulkan manifest from `/usr/share/vulkan/icd.d/nvidia_icd.json` only,
which is where Arch keeps it. NVIDIA's own `.run` installer puts it in
`/etc/vulkan/icd.d`, and Fedora names it `nvidia_icd.x86_64.json`; on such a
host the seat got no manifest at all and Vulkan saw no GPU, with only a line in
the provisioning log to say so. Reported by someone who worked around it by
mounting the host's `/etc/vulkan/icd.d` into the seat. The manifest is now
looked for in `/etc`, `/usr/local/share` and `/usr/share`, in the order the
Vulkan loader itself uses, under both names, and the log says which file it
came from. A `library_path` with a directory in it is cut down to the file
name, since the host's directories mean nothing in an Arch seat and a bare name
is what lets 32 bit games find their half of the driver.

The DLSS files had the same Arch path in them: `libnvidia-ngx` and the wine
DLLs are now also found in `/usr/lib64` and `/usr/lib/x86_64-linux-gnu`.

Seats do not have to be provisioned again on Arch. On a host that was affected,
provision the seat once, and a disk device added by hand for the manifest can
go. Tested against the file layouts of each distribution, not on a real Debian
or Fedora host.

## 0.55.0

**Seats have to be provisioned again**, generation 76. Until then a seat keeps
its old entries, and the daemon places the new script before it writes any that
name it.

- **Quitting a game in Moonlight ends it.** Games and launchers from Faugus,
  Lutris, Heroic and the rest were detached commands that Sunshine forgot the
  moment it started them, so "Quit" stopped the stream and left the game
  running. A game without a way out of its own menu, Schlong among them, could
  only be ended from a terminal. Each one now starts in a systemd scope of its
  own, through the new `polyseat-game`, and quitting stops that scope: SIGTERM
  to everything in it, SIGKILL after ten seconds. A cgroup because nothing else
  reaches all of it: one Proton game through Faugus sat in seven sessions. A
  client that only drops keeps its game, as before. Steam's own games are left
  to Steam. Tested in a seat with a Proton game through Faugus, every process
  of it gone after the stop; not yet with a quit from Moonlight itself.
- **A Sunshine that crashes no longer takes the game with it.** The game used
  to live in Sunshine's own cgroup, and systemd stops a whole cgroup when it
  restarts a unit.

## 0.54.0

**Seats have to be provisioned again**, generation 75: one changed line in the
framerate cap.

- **Capped games answer up to a frame sooner.** The framerate limiter now waits
  after a frame is handed over rather than before, `fps_limit_method=late`,
  which is MangoHud's own default. Polyseat asked for `early` since 0.1.0
  (apart from 0.29.0) in the belief that it was the fresher of the two. It is
  the other way round: MangoHud's example file says "early = wait before
  present, late = wait after present", so with `early` every finished frame sat
  out the rest of its interval before it reached the stream. That cost every
  capped game up to one frame, and most where the interval is long: Schlong
  with frame generation renders 30 real frames for a 60 fps client, and each
  waited up to 33 ms. Switched live in a seat while it was being played, the
  player found it more direct and, if anything, smoother, and the game's own
  log showed the same even 30 frames, 33.3 ms apart, before and after.

## 0.53.2

**NVIDIA seats get their GPU again under Incus 7.7.** After the host updated
from Incus 7.6 to 7.7, every NVIDIA seat stayed on "starting" and never became
ready. The container ran, but nothing in it could use the card: `nvidia-smi`
said "Failed to initialize NVML", Sway could not create a renderer and was
restarted by systemd hundreds of times, and Sunshine, which waits for Sway,
never came up. Incus 7.7 now passes the card's ID to NVIDIA's container hook
where 7.6 passed `none`, and the hook then puts the driver's control nodes
into the seat without allowing the seat to open them. `/dev/nvidia0` opened,
`/dev/nvidiactl`, `/dev/nvidia-uvm` and `/dev/nvidia-modeset` were refused.
Each seat on NVIDIA now gets these four nodes as devices of its own, which is
what Incus itself writes for them when the hook is not in use. On an older
Incus they do no harm.

Seats do not have to be provisioned again. Starting a seat adds the devices
before the container comes up, so a seat that is stopped and started once has
its GPU back. Provisioning adds them as well, and stops a running seat for it,
because Incus cannot put them into a running one. Checked on this machine
under Incus 7.7: a seat without the devices had no GPU, and both the start and
provisioning gave it back.

## 0.53.1

**Games in a folder with a space in its name start from the seat's app grid
again.** Since 0.50.1 an entry in the grid names the game's folder so that the
game starts inside it, and it named it in quotes. nwg-drawer, which draws the
grid, removes every quote from an entry's command before it runs it, so the
folder fell apart at its first space and nothing started. DinoBones, Elden Ring,
Metal Gear Solid V and Viva Piñata were affected. Started from Faugus's own
window they worked, because Faugus sets the folder itself. The folder is now
written without spaces or quotes and `polyseat-capped -C` turns it back into the
path. The test for this now does what the grid does to the command, which the
old one left out.

The daemon updates the grid entries and `polyseat-capped` on its own. Seats do
not have to be provisioned again.

## 0.53.0

**Buttons no longer turn black when the pad selects them.** Proton starts
Xalia beside every Windows program, a helper that lets a gamepad move through
dialogs and marks the chosen control with a frame. That frame is a window with
its middle cut away by an X shape. sway ignores X shapes, so the part that was
cut away is drawn black and covers the control. Reported in NHSE started from
Faugus; in a seat a plain test window with a shape was black wherever the shape
removed it, and the same window without one was transparent. Xalia is now off
in seats. Windows dialogs are worked with the pad pointer, Select and Start held
together.

**Windows programs float at their own size.** sway placed every window from
Proton as a tile. A Windows window of fixed size then became a full-height
column with the form in its corner and black around it, and that column took
focus away from the windows in front of it. Anything Proton runs from Faugus,
Lutris or Heroic now opens floating at the size it asks for, as it would on
Windows. Games in fullscreen are not affected.

**Floating windows have a title bar** to drag them by with the pad pointer.
Before, a floating window could only be moved with Super held.

Other shaped Windows windows, such as launchers with irregular outlines, still
show black where they should be transparent. That needs sway itself to honour X
shapes and is not part of this release.

**Seats have to be provisioned again** (generation 74).

Tried by hand in a seat before it was written down: the float rule and the title
bar were set at runtime and approved from the couch, and Xalia's black frame was
reproduced and measured. The release as a whole has not run on a seat.

## 0.52.0

**Windows can be closed without a keyboard.** sway draws no close buttons, so
the only way to close a window in a seat was Super+Q, which a client with a
gamepad and no keyboard does not have. The bar now carries a Close button next
to the title of the focused window, and it closes that window. The title beside
it says which one that is before the click.

**Focus follows a click, not the pointer.** Until now a window took focus as
soon as the pointer passed over it, which is sway's default and not what anybody
used to another desktop expects. With the Close button it was also wrong: on its
way up to the bar the pointer crossed the window under the button, focused it,
and the button closed that one. A window is now focused by clicking into it, A
on the pad. Scrolling still goes to the window under the pointer, and a new
window is still focused when it opens.

**Seats have to be provisioned again** (generation 73). That writes the new bar
and sway config and restarts the session.

Not tried on a seat yet.

## 0.51.0

**Steam hears the controller only while Steam is in front.** Playing a game
outside Steam, Animal Crossing in Eden for one, a press on the Xbox button
opened Big Picture on the other workspace, and from then on every button went
to Steam as well as to the game. Steam never grabs a pad. It reads it alongside
the game, and once it has a window of its own it acts on what it reads, whether
anybody can see that window or not. A Steam nobody has signed in to opens Big
Picture on the Xbox button even from the silent start. Steam's own switch,
"Guide button focuses Steam", made no difference: Big Picture opened with it
set in `config.vdf`, in `localconfig.vdf` and through Steam's settings call.

A new helper in every seat, `polyseat-steam-pad`, keeps a second pad for each
controller, the Steam pad. It carries the presses while gamescope (or a Steam
window) is focused in sway and lets go of everything as soon as something else
is. Steam is started with `SDL_GAMECONTROLLER_IGNORE_DEVICES_EXCEPT` naming the
Steam pad, so it opens that one and leaves Sunshine's pad alone. Steam passes
the exception on to the games it starts, so a Steam game sees the Steam pad
only, and where Steam Input wraps it, only Steam's virtual pad. Everything
else the session starts is told to ignore the Steam pad. Sunshine's pad itself
is untouched, so Eden's and every other game's controller bindings stay as
they were. Rumble from a Steam game is passed from the Steam pad to Sunshine's
pad. The pointer helper skips the Steam pad.

**Seats have to be provisioned again** (generation 72). That installs the
helper, the new environment of the session's units and the new
`polyseat-steam`, and restarts the session.

Measured in seat vince with a stand-in for Sunshine's pad (045e:0b13, with
rumble) and Steam's own logs. With Eden's workspace focused and Big Picture
open, the Xbox button and A reached the game's pad and nothing reached Steam.
With gamescope focused, the Xbox button opened Steam's menu. A rumble effect
uploaded to the Steam pad was uploaded, played and erased on the pad behind it.
With Steam Input wrapping the Steam pad, DREDGE held Steam's virtual pad and
not the Steam pad underneath. A real controller through Moonlight has not been
tried yet.

## 0.50.1

**Faugus games start in their own folder.** A Faugus game picked in Moonlight or
in the seat's app grid was started without a working directory. Sunshine then
used /usr/bin and the grid used its own. Faugus changes into the game's folder
only for a start out of its own window, so a game that opens its files relative
to where it was started could not find them. Elden Ring looked for `Data0.bhd`
in the wrong place and stopped on a white screen with a `Dantelion2 Panic`
in `CSEblFileManager.cpp`. Moonlight's entry now carries Sunshine's
`working-dir`, and the grid's entry changes there with `env -C`, because
nwg-drawer ignores `Path=`. A folder name with `"`, `$`, `\`, `%` or a
backtick in it gets neither and starts as before.

No seat has to be provisioned again. The entries are rewritten on the next scan.

Reproduced in a seat before the change: the same game crashed every time
started from the home directory and ran when started from its folder.
The new scan and the new launcher line were run in that seat. Starting from
Moonlight and from the grid with the new daemon has not been tried yet.

## 0.50.0

**Resuming a game resumes it.** Leaving Moonlight without quitting and coming
back started the game a second time instead of returning to it. The daemon had
been closing the application in Sunshine as soon as a client left, so that the
next connection would be a launch and get the right size; a launch also runs the
entry's command, and that is what started the game again. Nothing is closed any
more. The size comes from Sunshine instead: the seats' build now carries a
second patch that runs the resize, the framerate cap and the session marker
again when a client resumes, with that client's values. The app list is not
reloaded while a game waits to be resumed either, since a reload makes Sunshine
forget it; it is reloaded once the game is quit in Moonlight.

**Seats have to be provisioned again** (generation 71) to get Sunshine
2026.914.233613-1.2. A seat on the old build resumes the game but at the size it
was left at, which is how it behaved before 0.31.10.

Built and unit-tested here; a resume against the new Sunshine in a seat has not
been run.

## 0.49.0

**Uploads over 4 GiB arrive whole.** A folder dropped on a seat card went up
as one request, and Firefox ends an HTTP/2 request body at 4 GiB less one byte
whatever length it announced. A 6.6 GB game folder arrived as its first
4 GiB and the upload failed with `request declared a Content-Length of
6656486238 but only wrote 4294967295 bytes`. Reproduced with Firefox 159
against a test server before anything was changed. The interface now sends a
drop as several requests of at most one GiB: small files bundled, and a file
larger than that in pieces the seat puts back together as the player,
under a hidden name until the last piece is in. The progress line runs across
all of them, and a drop that fails part way says what had already arrived.

A single file over one GiB only goes into a seat that is running. A seat that
is switched off is written through the Incus file API, which cannot rename, so
the file would carry its name while it is still incomplete. Several smaller
files still go into a seat that is off as before.

Not yet clicked through in the real interface: the piece script ran as the
player in a seat and put three pieces back together byte for byte, and the
splitting was run under node, but a real upload over 4 GiB through the page
has not been made.

## 0.48.0

**Games from the EA App and Ubisoft Connect are shared like any other.**
Both run inside a Faugus prefix and install their games into a directory of
their own in it, `Program Files/EA Games` for the EA App, which kept them out
of the shared folders: moved out and pointed at, the store no longer knew
them, and an entry in another seat with a new prefix would start them without
the store they need. Now the daemon makes that directory a link to the
member's shared folders, before it reads Faugus on every round. A store
installs straight into the shared folders from then on and finds its games
where it put them, and the pool carries them to every seat like any folder.
Games that were in the store's directory already are moved into the shared
folders first, once nothing in them has changed for ten minutes and nothing
runs out of them, so a paused download is left alone.

A Faugus entry for such a game, made once where it was installed, reaches
every member that has the same store installed through Faugus, in that
member's own prefix of the store and with its runner. That is the one step
that stays by hand in a seat: install the EA App or Ubisoft Connect from
Faugus there and sign in with the seat's own account, since a licence belongs
to an account. Whether a seat's EA App then lists the game as installed or
first checks the files has not been seen yet.

Epic, Rockstar and Battle.net are not linked: the first two keep their
launcher among their games, and Battle.net installs every game straight into
Program Files. Epic is what Heroic is for.

**Heroic is in every seat, and its games are carried like Lutris's.** Epic,
GOG and Amazon games installed with Heroic anywhere appear in every other
seat's Heroic and as Moonlight cards. Heroic used to be a flatpak somebody
could pick in the software section, and a game installed with it stayed in
that seat; it is now installed into every seat from Heroic's own pacman
package, version 2.22.4, pinned by checksum, and gone from the software
catalog. That package names libappindicator-gtk3 and http-parser, which
Arch does not have; nothing in it links either, so pacman is told to take
both as there. Tried in a seat: it installs and no library is missing.

Before it reads Heroic, the daemon points it at the member's shared folders
as the directory it installs into, unless somebody chose a directory other
than Heroic's own ~/Games/Heroic, so a game installed from then on is shared
from its first byte. One installed before is moved with Share in the Heroic
section on the host. Every seat signs in to Epic, GOG or Amazon in Heroic with
its own account, as with Steam.

The next software update of each seat installs Heroic; no seat needs building
again.

## 0.47.4

**Share says what is in the way.** Sharing a Faugus game was refused with
"Faugus is open here" while no Faugus window was open anywhere: the EA App,
started through Faugus, sat in the tray and kept Faugus's runner alive, and
the runner writes the whole game list back when it ends, which would have put
the moved game's old place back. The refusal now names what runs, "Faugus is
running EA App here", the title as Faugus shows it, and "Faugus is open" only
when it is the window.

Lutris had no such check at all, because it keeps no list it would write
back. What it can do is run the very game being shared, and the move then
pulled its folder out from under it. Share on a Lutris game now waits while
any of the person's processes runs out of that game's folder, and says
"Lutris is running Madison here" when one does.

No seat needs building again.

## 0.47.3

**A game taken out of a launcher no longer stays listed under it.** The pool
carries a Lutris or Faugus entry from the member that made it to every other
one, and kept what it learned from that entry until the folder itself left the
pool. A game moved from Lutris to Faugus on the host therefore went on being
listed under Lutris in the library, and the Lutris entries written for it in the
seats stayed beside the new Faugus ones: Madison has been in both since the
move on November 3rd. Now, once the member the entry came from no longer has
one for that folder, the daemon forgets it, takes back the entries it wrote
from it in the other members, and lists the game only where it still is. An
entry another member made by hand is never touched, and the first member to
offer the game again in that launcher carries it from then on.

No seat needs building again.

## 0.47.2

**A new seat no longer stalls on its one package mirror.** The Arch image a
seat is built from names a single mirror, mirrors.kernel.org in Dallas, and
pacman gives up the whole transaction when it slows to nothing for ten
seconds. That stopped joser's provisioning in September and louis's today, at
the step that fetches a gigabyte or two. A seat whose list still has one server
now gets Arch's own geo mirror first, then the first four of the host's list
when the host is an Arch or an Arch derivative, then the image's mirror as the
last resort; the original is kept beside it as `mirrorlist.image`. A list with
two servers or more is somebody's choice and is left exactly as it is.

No seat needs building again: it happens at the start of the packages step, so
on the next provisioning or software update of a seat that needs it. The list
was generated from this host's and every mirror in it answered.

## 0.47.1

**The library has a section per launcher.** Steam, Lutris, Faugus and the folders no launcher carries each have a heading now, with their games in the pool, the ones waiting after an uninstall, and the host's Share list for that launcher below them. Until now all of it was one table and the launcher showed only in the small print. A folder is under every launcher that carries an entry for it, which the daemon now reports per folder; a folder whose Lutris or Faugus entry has not been read yet stays under "Other folders" until the next round has read it. The columns line up across the sections.

No seat needs building again. Looked at with made-up data, at desktop width and at phone width.

## 0.47.0

**Faugus is carried like Lutris.** Every seat now has Faugus Launcher, 2.5.6
from a package of this repository, since it is in no Arch repository. A game in
a seat's Faugus is a Moonlight card that starts it directly, and one whose
folder is in the shared directory appears in every other seat's Faugus by
itself: the daemon reads the entry where the game was added and writes one from
it wherever the folder arrives, with that seat's own prefix, so its own saves,
and the Proton CachyOS the seat already has instead of a second download. On
the host, the Library section lists Faugus's games beside Lutris's, and Share
moves one into `~/Games/shared` and points Faugus and its desktop shortcut at
the new place. Launch arguments and commands run around a game do not travel,
and nothing is written while Faugus is open, because it would save its own list
over the new entry.

The machinery is now one piece for both launchers, `share.go`. Nothing about
Lutris changed on the way, apart from a folder that Faugus moves on the host
being followed by Lutris's entries for it too, and the other way round.

**Seats need provisioning** for Faugus itself, Generation 70. The cards and the
carried entries need nothing else. Tested against copies of the host's and a
seat's Faugus, and the launch command Faugus builds from a written entry was
checked inside a container with the package installed; no game has been started
from a carried entry yet.

## 0.46.0

**Steam's screensaver stays off a running game.** Steam counts input and a
cutscene has none, so five minutes into one the screensaver came up over the
game. The switch is `WhileInGame` in Steam's `config.vdf`, on by default and kept
per installation, so every seat had it on. It is now turned off along with the
default Proton, in a seat being built before its Steam first starts as well as
on the six hourly pass, and a seat where it was turned on gets it turned off
again. The idle screensaver over Steam's own menus stays.

No seat needs building again. A running seat picks it up on the next pass that
finds its Steam idle, which closes Steam for a moment the way that pass already
does. Steam was measured reading the switch in a seat nobody has signed in to, and
keeping it across a restart, but the first sign in has not been tried, and neither
has a cutscene longer than five minutes.

## 0.45.0

**A shortcut to a game reaches Moonlight too.** Eden writes a desktop entry per
game, and those showed up in the seat's grid while Moonlight's list, which comes
from Steam, Lutris and `~/Applications`, never heard of them. An entry in
`~/.local/share/applications` with `Game` in its categories is now a card with
the entry's icon, unless it is hidden, its program is gone, or it starts a Steam
or Lutris title that already has a card. The entry stays the one row in the grid.

No seat needs building again, the cards appear within a minute of the daemon
being updated. The scan was run against two real seats and found the right games
with the whole path to the ROM, and the command is tested against a copy of the
splitting Sunshine does, but no game has been started from Moonlight this way.

## 0.44.0

**The on-screen keyboard is smaller, dark, and in the language of the seat.**
squeekboard filled half the screen in white with a height no setting changes,
showed US keys in a German seat, and sat underneath the application grid, so
pressing L3 there opened it where nobody could see it. It is replaced by Stevia,
which takes its layout from the seat's keyboard language at run time, about a
quarter of the screen tall and on top of the grid. It runs only while it is open.
A language Stevia has no layout for gets the US keys. Built as a package of its
own because it needs a patch to run on sway, see `packaging/stevia`. A seat built
before this keeps squeekboard installed and unused.

**An emulator stays in the grid beside shortcuts to its games.** Eden writes a
desktop entry per game, each naming Eden's own path, and one of them was enough
to take Eden itself out of the grid while it stayed in Moonlight. The same
comparison let a shortcut to Lutris game 23 hide game 2.

Seats need building again, generation 69. Tried in one seat with simulated
presses, typing into the grid's search field in German. A real controller over
Moonlight, the keyboard over a running game, and 4K in this exact build have not
been tried. If the grid is opened while the keyboard is already open, the grid
covers it: press L3 twice.

## 0.43.1

**AMD cards are no longer described as never having run.** Testers have run
Polyseat on AMD hardware and no problem specific to the card has come back, so
the installer, the warning in the web interface, the README and the hardware
report template stop saying otherwise. `docs/amd.md` says how far that goes:
whether a card encodes in hardware has still not been reported. No seat needs
building again.

## 0.43.0

**A controller's mouse can be seen in a game.** A Steam Input mouse binding
moved the pointer without showing it, because Steam sends those over XTest into
gamescope and sway, which draws the pointer, never hears of them. Crusader Kings
III could be clicked on but not aimed at. gamescope now runs with
`--force-grab-cursor` and draws the pointer itself, confirmed in Crusader Kings
III with a controller, and a Siri Remote and Moonlight on iOS with touch work as
before. Events written straight into the absolute mouse did land in the corners
of the screen, so if a client's pointer does that, this is the change to look
at. Seats need building again, generation 68.

## 0.42.2

**An uninstalled title leaves the list as soon as it is gone.** Uninstall
answered only after Steam had been started again in every seat it closed, and
that took about two minutes on 2026-10-30, so the title stayed in the list
until somebody reloaded the page. Steam is now started again behind the
answer, and the button reads Uninstalling… while Steam is being closed and
the copies deleted. No seat needs building again.

## 0.42.1

**A failed update can be tried again.** When installing a release failed, a
lookup that failed while the network was down for instance, the Updates panel
and the line at the top showed the error and no button, and Check now did not
bring one back: the only way past it was restarting the daemon. Both now offer
Try again whenever installing from here is possible at all. Nothing else
changed, and no seat needs building again.

## 0.42.0

**A game uninstalled everywhere no longer comes back.** Uninstall deleted every
copy, but a Steam that was running at the time never noticed: Steam reads its
library when it starts and not again, so it kept the game as installed, and
its next update found every file missing and downloaded all of it again. The
pool took that for a fresh install and gave the game straight back to every
seat. Assassin's Creed Black Flag Resynced did exactly that, 56 GB on the host
the day after it was uninstalled.

Two things now prevent it. Steam in every seat that has the game is closed
before its copy goes and started again after, unless somebody is streaming
from that seat. Steam on the host is closed and started again only if you say
yes to the question Uninstall now asks, since somebody may be sitting at it.
And a Steam game uninstalled everywhere is withheld: if any library has it
again, the pool leaves that copy where it is and the Library section lists it
under the table, with **Share again** for a game you really did install again
and **Uninstall** for one Steam fetched by itself. Folder games are not
withheld; nothing puts a deleted folder back on its own.

No seat needs building again.

## 0.41.1

**0.41.0 did not start.** The route behind the new Share button overlapped
with the one that offers a title to a seat, and Go's router refuses such a pair
when it is registered, so the daemon panicked before it served anything and
the web interface never came up. The route has its own path now, and a test
builds the whole router so a clash like it fails there and not on a host.
Nothing else changed, and no seat needs building again.

## 0.41.0

**A game installed through Lutris now turns up in every seat's Lutris**, and
from there in Moonlight and the app grid. The pool always carried the folder,
but the Lutris entry stayed behind on the machine that installed it, so the
other seats had the files and nothing that started them unless the folder
brought a `polyseat-setup.sh`. The daemon now reads the entry where the game
was installed and writes one in every member the folder reaches, as that
member's own person, pointing at its own copy and naming its own Proton build
(the host's `Proton-CachyOS Latest` is a seat's `proton-cachyos`). Only the
program, prefix, working directory, arguments, architecture and build travel;
launch hooks and environment do not, and every path is held inside the folder.
An entry the daemon wrote goes again when its folder does. Folders with a
`polyseat-setup.sh` are left to it, so Viva Pinata is unchanged.

**The host's Lutris games can be shared with a button.** Lutris installs to
`~/Games` by default, one level above `~/Games/shared`, and a game unpacked by
hand lands there too. The Library section lists them, and Share moves one into
`~/Games/shared` on the same disk and points the host's entry at the new place.
Refused while the game is running, and never offered for `~/Games/umu`.

None of it is on a timer. Lutris is read after a folder moved, at startup,
when the host's Lutris changed, and on Sync now, which also picks up an entry
added by hand; the read does not start Lutris and takes about 60 ms in a seat.

No provisioning needed: the helper is handed to the seat with every call, and
it uses the Python and PyYAML that Lutris already brings.

## 0.40.0

**No game started out of Steam any more, in any seat.** Steam showed it as
running, nothing came up, and the launch held a core at 100 % until Steam was
restarted. Native and Proton alike, found with Valheim and Dredge in vince and
reproduced in joser. It came with the Steam client of 2026-10-13 and not with
anything in Polyseat: the last game that started in vince did so that morning.

The framerate cap reaches Steam through `polyseat-capped`, so MangoHud's OpenGL
shim is preloaded into everything Steam starts, and Steam appends its overlay
behind it. With the new overlay that pair hangs any program at all before
`main`, `/bin/true` included. The overlay asks for the real `dlopen` with
`dlsym(RTLD_NEXT)`, the shim answers that call from inside itself, and so hands
the overlay its own `dlopen` back, which it then jumps into forever. MangoHud's
master has a fix that trades this hang for another one, in every `$(...)` of a
launch script, and a segfault under OpenGL (flightlessmango/MangoHud#2177).

Seats now get the shim from a package of Polyseat's own, MangoHud 0.8.4's with
one patch that hands every lookup it does not hook on to the next `dlsym`, and
it installs beside the distribution's MangoHud rather than over it. OpenGL
games keep their cap: glxgears with the overlay preloaded runs at the 30 fps it
was capped to, Valheim native under OpenGL starts with MangoHud loaded, and
Dredge starts under Proton. `packaging/mangohud-shim` has the measurements and
how to build it.

**Seats need provisioning again**, recipe generation 67: `polyseat-capped`
points at the new shim, and the recipe installs it. Updating a seat's software
installs the package too, but only provisioning rewrites the script that uses
it.

## 0.39.0

**A game can be uninstalled from every seat at once.** The library's button
for a title used to take it out of the pool and leave the seats alone, and that
lasted about a minute: the next pass found a finished install in any seat still
holding it and took it straight back into the pool. Getting rid of a game meant
uninstalling it inside every seat by hand. The button is now Uninstall, and it
deletes the title from the pool, from every seat taking part in the library and
from the host's library, Steam titles and shared folders alike.

Nothing is deleted while anybody is playing it: if one copy is in use, by the
same test that holds back an update, every copy stays and the message names the
seat. A watched library the daemon only reads from refuses it as well, since its
copy would come back. Each seat's `compatdata` for the title stays, because that
is the Proton prefix and usually holds the saves; `shadercache` and
`downloading` go. A seat that had uninstalled the title itself forgets that, so
installing the game again later shares it like a new one.

No provisioning needed, the daemon alone changes.

## 0.38.0

**A game left running rendered flat out once nobody was watching.** A seat caps
its games at the framerate the client asked for, and took that cap off again
when the client left. That was written on the belief that MangoHud reads its
file once, when a game starts, so that removing it would cost a running game
nothing. MangoHud rereads the file while the game runs. Somebody who
disconnected without quitting therefore left a game behind with no limit at
all, and since the seat also asks for a present mode that never blocks, nothing
else held it either: one game was found at 220 % of a core with no client, and
an OpenGL test program in a seat went from 60 to about 7000 frames a second
every time the cap was removed, and back every time it was written.

The cap now stays. A client arriving sets it to its own rate, as before, and a
game that was already running follows within seconds. Once the stream has
stayed gone, the daemon sets it to the rate of the seat's own mode, in the same
step that puts the mode back, where it used to remove it. Sunshine no longer
runs anything for the cap when a client leaves.

Measured in a seat with a Vulkan and an OpenGL program running throughout: the
cap removed and rewritten by the old script, then the same sequence with the
new one, where both stayed at 60 through every step that used to release them,
followed a 120 fps client up and came back to 60 for the seat's own mode.

**Seats need provisioning again** for this, recipe generation 66: the script and
Sunshine's configuration both change. Until a seat's Sunshine has been
restarted it still asks for the cap to be taken off, and the new script answers
that by leaving it alone.

**Not measured:** a real game through a real disconnect and reconnect on the
released build. The measurements above are from test programs, with the script
run by hand the way Sunshine and the daemon run it.

## 0.37.0

**A stream stuttered with nothing wrong with it.** On a wired connection, with
every statistic on the client clean, a game streamed out of a seat still
hitched a few times a second. It was not the network and not the encoder: 60.00
frames a second left the seat and not a packet was lost. Five to eleven of
every hundred frames were the picture before, sent again, and for each of those
another one was never sent.

The cause was Sunshine's capture on sway. It asked for a frame on a clock of its
own, which made sway produce one whether the game had drawn anything new or
not, and depending on how that clock happened to stand against the game's the
same picture went out twice. A seat now runs the same Sunshine release with one
patch that takes a frame when sway has a new one, and its output runs at twice
the rate the client asked for, so that a frame the game delivers a little early
has somewhere to go. Measured on the same seat, game and client, before and
after: 5 to 11 repeats in a hundred down to none, at 60.00 frames a second,
over seven connections.

Both halves are needed and each was measured without the other. The patch alone
delivered 54 to 57 frames a second, and the faster output alone was clean on one
connection and one repeat in ten on the next.

**A seat's Sunshine is built here now.** It is LizardByte's 2026.914.233613
with `packaging/sunshine/wlgrab-event-driven.patch`, published as a package on
a release of this repository and checked against a checksum in the source
before it is installed. The web interface of that Sunshine names Polyseat as
its publisher, so that a problem with it is brought here. The recipe and how to
build it are in `packaging/sunshine`. The change itself is open with LizardByte
as #5751 and #5748; when a release of theirs carries it, the seats go back to
their package.

**The interface shows twice the client's rate while somebody is streaming.** A
seat serving a 60 fps client reads `3840x2160@120Hz now`. That is the output's
rate and it is meant to be; the stream is still the 60 the client asked for.

**Not measured:** a client asking for 120 frames a second, which puts the
output at 240 Hz; a game running directly on sway rather than through Steam;
and an AMD host, where the package is the same but the encoder is not.

**Seats have to be built again for this: recipe generation 65.** Provisioning
replaces the Sunshine package and the script that sizes the output. A seat
built before keeps stuttering exactly as it did.

## 0.36.0

**A client that came back with a different size got the old one.** Leaving
without quitting keeps the application running in Sunshine, and connecting
again within the next minute resumed it. A resume runs none of the commands
that size the seat, so a client that changed its size in between - a split
screen going from side by side to top and bottom, a phone turned round - was
streamed the size it had before. The daemon now follows each seat's Sunshine
log and closes the application the moment a client leaves, unless it is back
first, so every connection is a launch sized for whoever makes it. Every
application is detached: Steam and a running game carry on, and picking the
same entry lands back in them.

**A brief drop no longer changes the seat's size twice.** Sunshine used to put
the seat's own size back the moment a client left. With the application now
closed on every drop, that would have put a game through two mode changes for a
reconnect at the same size, so the daemon puts the size back itself once the
stream has stayed gone for 45 seconds, as it already did after any stream that
ended some other way.

**Seats have to be built again for this: recipe generation 64.** The change to
the size is in the seat's Sunshine configuration. A seat built before still
gets the right size on every connection, but goes back to its own size and up
again on a brief drop until it is provisioned again.

## 0.35.1

**Signing in to Steam ended on a black screen.** 0.35.0 put the sign in window
of a new seat on the screen and stopped there. Steam starts without a window,
so once the sign in was done there was nothing left to show, and nothing said
that Steam had to be picked a second time. The seat now waits for the sign in
to finish and opens Big Picture after it.

**Big Picture was asked for again while it was on the screen.** After a sign
in, and whenever gamescope has had nothing to show for a moment, its window
comes back without the name the seat looked for it by. Picking Steam in
Moonlight then asked Steam for Big Picture every five seconds for a minute and
a half. The window is now recognised by the process it belongs to as well.

Everything 0.35.0 says applies, including that seats have to be built again:
recipe generation 63.

## 0.35.0

**A new seat could not be signed in to Steam.** Steam runs inside gamescope,
and gamescope only shows the windows Steam tells it to, which Steam does once
Big Picture is up. A Steam nobody has signed in to has no Big Picture, so its
sign in window existed and was never on the screen: picking Steam in Moonlight
gave a black screen, in every seat built since 0.30.0. Seats signed in before
that never met it. Picking Steam now puts that window on the screen. After
signing in, pick Steam again if Big Picture does not follow by itself.

**Steam in a seat's launcher does something.** Started from the grid on the
desktop, Steam opened on the other workspace, where it lives, and the desktop
stayed as it was. The entry now switches to Steam and opens Big Picture, the
way picking Steam in Moonlight does.

**Seats have to be built again for this: recipe generation 62.** Both are
files inside the seat, and a seat built before keeps the old ones until it is
provisioned again, which restarts it once.

## 0.34.0

**The launcher in a seat is drawn for the client that is connected, not for
the one before it.** A seat's grid of applications takes its size when it
opens, and the session opens one at the seat's own resolution before anybody
connects. A client connecting changes the resolution and asks for the grid,
and a grid that was already open was left as it was: a 4K client got the small
icons meant for 1080p until the grid was closed and opened again, and a phone
connecting after a television got the doubled ones. The grid is now opened
again whenever its size no longer fits the screen.

**The doubled grid needs a screen that is wide as well as tall.** The size was
decided by the height alone, doubled from 1800 pixels up. A client that shows
two seats side by side on one television asks each for 1920x2160, and seven
doubled columns do not fit into that: the grid came up with five. It is now
doubled only from 2880x1800 up, so 4K is as it was, and half a television or a
phone held upright gets the grid that fits it.

**Seats have to be built again for this: recipe generation 61.** The launcher
is a script inside the seat, and a seat built before keeps the old one until it
is provisioned again, which restarts it once.

## 0.33.1

**Pairing a device again after cancelling it was refused for five minutes.**
A client that cancels pairing does not tell the seat, and Sunshine keeps the
request it left behind for five minutes. Until it expired, every new attempt
from the same client was turned away with "A pairing session with this
uniqueid already exists", seen with Selenite. The pairing panel now lists each
device that is waiting for a PIN with a Discard button: discard the old
request, then pair again. Nothing in the seats changes, a restart of the
daemon is enough.

## 0.33.0

**NVIDIA seats get the driver's application profiles, and sway gives video
memory back.** The driver reaches a seat through libnvidia-container, which
brings its libraries but nothing of `/usr/share/nvidia`, where NVIDIA keeps its
built in profiles. Every process in a seat ran without them, including the one
that stops Xwayland and wlroots compositors like sway from holding on to video
memory they have freed. Measured in a seat: after the output was switched
through 4K and 1440p back to 1080p, sway held 187 MiB, where it now holds 42.
Every seat on a card paid that difference after a single client connected in
4K. The host's `/usr/share/nvidia` is now mounted read only into every NVIDIA
seat, so the profiles follow the host's driver through updates. A host whose
distribution keeps them elsewhere starts its seats as before, without them.

**Seats have to be built again for this: recipe generation 60.** The mount is
an Incus device, and a seat built before only gets it when it is provisioned
again, which restarts it once.

## 0.32.3

**Games with a Steam shortcut appeared twice in a seat's launcher.** A seat's
launcher lists every desktop entry it finds, and Polyseat leaves out its own
entry for a game Steam already made a shortcut for. The scan that finds
Steam's shortcuts has run as the player since 0.32.0, and in a directory the
player cannot enter, where `find` quietly runs nothing: it answered that there
were none, and each such game was listed twice, seen with Bus Simulator 21,
DREDGE and Project Zomboid. Every command the daemon runs in a seat now starts
in `/`. The doubles go away on their own within a minute of the update.

No seat needs to be built again.

## 0.32.2

**The daemon can be restarted while somebody is streaming.** With anybody
playing, the update banner and the Updates panel offered only a disabled
"Restart when nobody is playing", so a stream left running in an empty room, or
an update that could not wait for a game to end, meant waiting or a shell.
Beside it there is now "Restart anyway", which asks once before it does
anything. Seats, games and streams keep running through a restart; what drops
for a moment is every controller, while the input brokers restart with the
daemon. The plain "Restart now", and the restart offered after preparing the
machine, ask the same question when somebody started streaming after the page
was drawn, instead of only showing the refusal. A restart refused because the
machine is being prepared is still refused, with no way past it.

No seat needs to be built again.

## 0.32.1

**0.32.0 had no Arch package.** One of its new tests checks that a setup
script's background child is gone once the run is ended, and it counted a killed
process that nobody had reaped yet as still running. The Arch package is built
in a container whose first process reaps nothing, so there the child stayed a
zombie, the test failed and makepkg refused to build. The test now counts a
zombie as gone. Nothing in Polyseat itself changed; the `.deb` and the `.rpm`
of 0.32.0 were built and are the same code.

Everything 0.32.0 says applies, including that seats have to be built again
(recipe generation 59) when coming from 0.31.x.

## 0.32.0

This release is an audit. On 2026-09-26 the daemon, the seat scripts, the input
helpers, the host scripts and the release workflow were gone through for places
where a player in a seat, a web page in a browser or a value in a request could
reach further than docs/security.md said, and for places where one slow or
hostile seat could stall the others. What was found is below, the serious part
first and in plain words. Each fix has a test that was seen to fail with the fix
taken out. Where the part that matters can only be seen on a running machine,
this says it has not been watched yet.

**A player in a seat could become root on the host through a link in the seat's
library.** The seat's library belongs to the seat and the player can put a
symlink anywhere in it; the daemon runs as root and resolved those links on the
host. Made the right link, a delivery created directories in any host path and
gave them to the seat, wrote a manifest over any host file and gave it to the
seat, harvested any host directory into the pool and handed it to every other
seat, or deleted a host directory that had a game's name. The host's own Steam
library and `~/Games/shared` were open to the same thing from the desktop user.
The daemon now reaches nothing below a member's directory by path: everything
is opened one component at a time without following links, and changed through
the descriptor that open returned, so there is no moment in which a link can be
swapped in. Links inside a game are still copied as links. The one thing you may
notice: **`~/Games` and `~/Games/shared` have to be real directories now.** A
`~/Games` that is a link to another disk is refused, with the reason in the
journal, where it used to be followed.

**A player could run code as the host's desktop user through a shared folder.**
A folder in the pool may carry `polyseat-setup.sh`, and the daemon ran it by
itself wherever the folder arrived, on the host as the owner of the Steam
library, who usually has sudo. Any seat can put a folder in the pool. **Setup
scripts now run only once somebody has allowed them**: the Library section lists
the scripts waiting, with their text and where they would run, and the approval
is tied to the script's sha256 and to that version of the folder, so a changed
folder asks again. A folder that arrived while a seat was off, or before a
daemon restart, now gets its setup when the seat is next running, which it
never did before. On the host a script never runs as root or as a system
account.

**A player could make root in their own seat write through a link in their
home.** Provisioning, the Moonlight app list, the game entries and every upload
were written into the player's home through the Incus file API, which writes as
root and follows links, so `~/.config/polyseat/pointer.conf` made a link to
`/etc/ld.so.preload` handed the player that file on the next rebuild. That is
root inside an unprivileged container, not on the host, but the player has no
sudo on purpose. All of it is written by the player now, through a script that
replaces a link at the name rather than writing through it, and the one step
that still runs as root there walks without following links. The scans behind
the app list and the session reads of the ten second sweep also run as the
player, under `timeout` inside the seat, so a FIFO in the right place no longer
stalls the daemon's view of every seat.

**Any file in `~/Downloads` that looked like an AppImage was run within a
minute.** The scan read an AppImage's name and icon by asking the file, and the
part of the file that answers is code from the file. A page that makes a
browser save something was enough. The scan now reads the filesystem inside the
file from the outside with `unsquashfs`, and every seat installs
`squashfs-tools` for it.

**Removing a title whose manifest named no directory removed every game in the
pool.** A manifest without an `installdir` still says which app it declares, and
the pool joined the empty name onto its common directory and removed that. It
now refuses.

**The interface could be driven from another web page.** The session cookie is
`SameSite=Strict`, and that was the whole defence; it does nothing for
`/api/setup`, which needs no cookie, so on a machine nobody had claimed any page
somebody on the network opened could choose the password. Every state changing
request now has to come from this page: a browser request marked cross-site or
same-site is refused, a body has to be JSON (or multipart for an upload), and a
request with neither `Sec-Fetch-Site` nor `Origin` still works, so `curl` is
unaffected. Bodies are bounded at 4 KiB for the endpoints that hash a password
and 64 KiB for the rest, and idle connections close after two minutes.

**And the password had less around it than it looked.** On a machine nobody had
claimed yet, a hand made session token was accepted by every guarded endpoint,
because the check ran with an empty key. Two claims at the same moment could
both succeed, the second silently replacing the first. Parallel guesses all went
through before the first failure was counted, each asking for 64 MiB, with no
bound on how many ran at once; now attempts are counted before the hash, at most
two hashes run at a time, IPv6 is counted per `/64`, and the current password in
the Account dialog, which had no limiter at all, has the same one. The user
name is no longer handed to anybody who asks `/api/session` without a session,
and a failed login no longer writes the typed user name, which is where
passwords get typed by mistake, into the journal.

**A seat's controller could still reach the host desktop.** The four hidraw
lines in the udev rule matched an attribute a hidraw node does not have, so
they had never fired; they match `HID_NAME` now, checked with `udevadm test`
against a real device. The uhid observer used to wait fifty milliseconds before
looking at a new device, so the rule mostly asked it too early; it looks at once
now and the rule waits for it, at most a second and only when an answer is on
its way. And a device the name list does not cover, which the broker finds and
seals half a second later, used to stay open to whatever had already opened it,
the host compositor and the host's Steam among them, and its joystick node was
not sealed at all. The broker now seals every node, marks the device so every
later udev event hides it too, and announces it as removed and added once so
that what holds it lets go. **That last part is unproven on hardware**: the rule
side was checked with `udevadm test`, whether a running compositor and Steam
really let go on the synthetic remove has not been watched.

**Smaller holes of the same family.** A seat name taken from the URL was turned
into a file path before anybody checked it, so `DELETE /api/seats/..%2F...`
removed a file outside the seats directory as root; every name is checked in the
store now. A static address was checked only for a slash, so a line break after
it put any `systemd-networkd` directive into the seat's network file; both the
address and the gateway are parsed now. Each seat's Sunshine password was an
argument to an Incus exec, which Incus keeps in its operation metadata and
prints in `incus monitor`; it goes over standard input now, and what is left is
Sunshine's own argv for the few milliseconds it runs. The script that installs
Proton in a seat put a release's URL, checksum and tag into what a shell reads
as double quotes, where `$(...)` runs; they are single quoted now. A Steam app
id with a space in it carried arguments of a player's choosing into a Moonlight
entry somebody else picks; only digits are accepted now.

**The generated certificate is no longer a certificate authority.** It carried
`IsCA` and the signing usage, which is harmless until somebody imports it as
trusted, and then its key is a file on this machine that can sign for any site.
New certificates are a plain server certificate. One that already exists is
kept, so no browser asks again; if you imported it, remove it there, delete
`cert.pem` and `key.pem` from the state directory and restart the daemon.

**The .deb and the .rpm are built from the release's tag.** They were built
from the commit that triggered the workflow, which comes after the tag on `main`
and could carry anything else from there, so the Debian and Fedora packages of a
release could differ from the Arch one beside them. The workflows also run
actions pinned by commit and an Arch image pinned by digest. The packages are
still not signed, and the checksum the update button checks proves a download
arrived whole, not who made it; signing is deferred on purpose and
docs/security.md says so.

**Nothing in the daemon's main loop waits for a seat any more.** The ten second
sweep visited the seats one after another, the app list was rebuilt inside it,
and the six hourly `pacman -Sy`, the Proton pass and the minute's library pass
ran in the same loop that delivers Incus's events. A seat that answered slowly,
which a player can arrange, held up every other seat and every event for
minutes. Each of those runs on its own now, and an operation such as Stop
cancels and waits for whatever is reading the seat before it touches the
container; before, a sweep could land an exec in the middle of a shutdown, the
shape of the exec that once hung Incus. The Proton pass also stopped replacing
the compatibility tools in a seat that was being provisioned at that moment.

**And some things that simply lost data or work.** A finished build wrote back
the seat record it had read minutes earlier, so a label, a pointer speed or an
address saved during a build was silently undone. A deleted seat came back as
an empty record when its delete finished. When a folder update failed part of
the way, the saves already carried into the new copy were removed with it. A
folder with a wine prefix was handed back and forth between the pool and the
seats forever after any update, a whole game at a time, because carrying the
saves made the copy look newer than its source. A host library reached through
a symlink was never found in use, so the pool replaced a game's files while the
host's Steam was playing it. Provisioning could close Steam, and the game with
it, while somebody was streaming through a reconnect. A seat that was already
running when the daemon started ran every player command as uid 1000 whatever
its record said.

**The seats themselves.** The gamepad pointer ended for the rest of the session
when a pad vanished during a rescan, which is when a stream ends; it survives
that now, is restarted if it dies, and sleeps instead of turning over ninety
times a second. The retry in `polyseat-steam` could start a Steam outside
gamescope, where the overlay does not work. Sunshine could start before the
session's display was imported. A line break in a client's or an application's
name made the session record invalid JSON and the card lost who was playing. A
large library stopped the box art and icon helpers from running at all, because
the kernel caps a single argument at 128 KiB.

**On the host.** `prepare.sh` called `python`, which Debian and Fedora do not
have under that name, and there it silently replaced a configured `library_dir`
with the default. `check-hardening.sh --fix` pinned whatever `kernel.sysrq`
was running, including 1, which lets a seat's keyboard reboot the host; it pins
a harmless value now. `update.sh` ran git as root in somebody's own checkout
and left files their next `git pull` could not write. `lan-bridge.sh` would add
itself beside a `br0` somebody already had, and now refuses. `uninstall.sh
--seats` removes the daemon's own `polyseatbr0` when nothing else uses it.
`reset-machine.sh` never found Incus's subvolumes on a root that is a subvolume
called `@`. The .deb and the .rpm now tell systemd about the unit they place.
Several seats starting together no longer race to create the management bridge
and leave all but one without it. A package download no longer fails on a line
slower than about 3.8 Mbit/s. On a machine with two NVIDIA cards the device node
guard checks the node of the card the seat actually has.

**The interface.** The library is fetched when something could have changed it
and otherwise at most every fifteen seconds, rather than on every change the
daemon pushes, which kept it reading every seat's manifests several times a
second during a provision; a game installed inside a seat can therefore take up
to fifteen seconds to show. A folder title with `#`, `&` or `/` in it is encoded
in every path the page builds, where it used to answer 404. Open pages no
longer hold a daemon restart for ten seconds.

**What behaves differently**, in one place:

- A shared folder's `polyseat-setup.sh` waits in the Library section until it is
  allowed, and asks again when the folder changes.
- `~/Games` and `~/Games/shared` on the host have to be real directories; a link
  is refused.
- A seat with a gateway and no static address is refused when it is saved;
  clear the gateway for DHCP.
- The Library view refreshes at most every fifteen seconds on its own.
- A script that drives the API from a browser page has to send JSON from that
  same page. `curl` and other clients that are not browsers are unaffected.

**Seats have to be built again for this: recipe generation 59.** Writing the
home as the player, `squashfs-tools`, the bounded scans, the pointer, the Steam
and Sunshine start order and the session record all live in the seat, and none
of it reaches a seat built before until it is provisioned again.

## 0.31.10

**A resumed stream came back at the seat's default resolution.** Leaving Steam
in Moonlight without quitting keeps the application running for a resume, and
45 seconds later the daemon counted the stream as over and put the seat back to
its configured size. A resume runs none of Sunshine's prep commands, so nothing
sized the seat for the client again: seen in vince as a 4K Apple TV streaming
1920x1080 after coming back. The daemon now closes the application in Sunshine
at that point instead, which runs Sunshine's own undo, and the next connection
is a launch that sizes the seat properly. Every application in a seat is
detached, so this ends no process, and Steam or a running game is still there
when the same entry is picked again. Coming back within the 45 seconds is a
resume as before, at the client's resolution.

No seat needs to be built again.

## 0.31.9

**The documentation says what the code does again.** It had stopped at 0.28
while the code went to 0.31.8, and the largest hole was the whole session
model. docs/architecture.md now carries it: Steam started with the session
inside gamescope, why the in-game overlay needs that and what it does without
it, Big Picture built when somebody asks and what the 218 MB buys, the two
workspaces, why picking Desktop restarts the pair and stands down for a running
game, the lock on a file descriptor, and telling this session's gamescope from
a dead one by age.

**Four subsystems had no entry anywhere:** the language, keyboard layout and
clock a seat takes from the host, the NGX half of the driver that DLSS needs,
the priority inversion that left Sunshine underneath every process it has to
keep pace with, and why the seat's Sunshine is a pin rather than the newest
release. docs/security.md gains the input device rename that came with
libvirtualhid and the file capabilities the packaged Sunshine carries, which is
what the pin is for.

**And some of it was simply wrong**, which is worse than missing: gamescope
described as optional and per game, an idle seat at 400 MB, three daemon flags
where there are five, the client's name said to be unavailable when Sunshine
has been supplying it since the pinned version, and a pointer speed two
changes out of date.

**The pointer slider could not reach the speeds the daemon allows.** 0.10 to
1.50 is the range, and the control in the interface ran from 0.15 to 1.20, so
neither end could be asked for from the page. Found by writing the sentence
that names the range.

**polyseat-bigpicture is gone.** It fought Steam's window into fullscreen and
corrected the one scaling question Steam asks; inside gamescope neither is
needed, so nothing has started it since 0.31.2, and it was still written into
every seat. What it knew is in docs/architecture.md now.
polyseat-bigpicture-watch stays, because a game going fullscreen still
dethrones Big Picture and something has to give it back.

**Seats do not have to be provisioned again.** The recipe generation is
unchanged on purpose: a seat has nothing to gain by being rebuilt for a script
nothing runs, and a rebuild would not have deleted it either. Provisioning
removes that one path outright, so a seat rebuilt for any later reason comes
back clean.

**M9 is in the repository.** It was measured on 2026-09-19 and left in a
directory outside the checkout. It answers what M8 was left with: after wlroots
merge request 5443, the only thing missing for HDR out of a seat is that the
capture client cannot say which colour it wants, and that is forty lines in one
file. spike/m8-hdr/README.md now also records why HDR is still not shipped.

## 0.31.8

**A running game was ended by asking for the desktop.** Picking Desktop in
Moonlight runs a refresh, refresh shuts Steam down, and under gamescope that
takes the running game with it. It had been that way since refresh existed and
nothing anywhere said so. The script now asks whether Steam has a game running -
the reaper Steam starts every game through carries the app id - and leaves
everything alone if it has.

**Two runs could overtake each other.** Picking Desktop starts a refresh that
takes half a minute; picking Steam a second later found no gamescope, started a
second one, and handed it a Steam the first was already building. A lock makes
the second wait and then ask its questions again. Proven in a seat: a refresh
and a Big Picture started a second apart, the second waited 30 seconds and then
opened, one gamescope.

**The gamepad pointer was sluggish.** 0.45 screens per second is two and a
quarter seconds to cross the screen. The two reports that lowered it in the
first place were about small movements, and what answered those was the curve
that gives most of the stick's travel to slow movement, not the ceiling. The
default is now 0.90, a screen in just over a second, and the slider still covers
0.10 to 1.50. A running seat takes the new value within a couple of seconds.

**Big Picture cannot be closed to save the memory, and the measurements are
now in the code** so that nobody spends another morning on it. An open Big
Picture holds 218 MB of video memory, and in seat vince:

| | result |
|---|---|
| `steam://close/bigpicture` | Steam shows its desktop window instead, 791 MB against 711 |
| closing the window from outside | screen empty, renderer keeps its surface, 221 MB of it |
| `SteamClient.UI.ExitBigPictureMode` | frees it, 557 MB against 760, and Big Picture will not open again |
| `steam://close/steam` | quits Steam |

The memory belongs to the renderer that drew the page, not to the window, so
only a restart returns it. Picking Desktop already does that.

Seats have to be built again for this: recipe generation 58.

## 0.31.7

**Big Picture is built when somebody asks for it, not at session start.** Steam
still starts with the session, because that is the part that takes fifteen to
twenty-five seconds and nobody should spend them after picking a game. The
window is not, because an idle seat was holding it for nothing.

Measured in seat vince, the same Steam on both sides of the question and ninety
seconds of settling each time:

| | memory | video memory |
|---|---|---|
| still | 1386 MB | 493 MB |
| Big Picture open | 1411 MB | 711 MB |

The window is 25 MB of memory, which is nothing, and 218 MB of video memory,
which is not: two seats here share one card, and a game wants every megabyte an
empty menu is holding. Building it on a warm Steam took 522, 616 and 607
milliseconds in three runs made in Sunshine's own command order, against 30 ms
for finding one already there. So the seat keeps the video memory and spends the
half second.

`polyseat-steam` starts the pair and stops. `polyseat-steam bigpicture` is what
Moonlight's Steam entry runs and the only thing that asks for a window. Picking
Desktop leaves the seat silent as well, so the video memory comes straight back.

**gamescope was not always being told which compositor to nest in.** It is
started with `--backend wayland`, and without `WAYLAND_DISPLAY` it does not
stop: it falls back to X11 and comes up on the session's own X server, where
sway sees an Xwayland window with a class and no `app_id`. Every rule the
session has for gamescope matches on `app_id`, so that window is never assigned
to workspace 2, never made fullscreen, and never found by the wait for Big
Picture. One line in gamescope's log is all it says:

    Error: xdg_backend: Couldn't connect to Wayland display.

The session's own runs inherit the variable and were fine. The daemon's runs do
not - it starts the script through `incus exec`, where nothing of the session
arrives - so every Steam the daemon put back after closing an idle one came up
in the wrong place. The script now looks the display up the way it already
looked up sway's socket.

Seats have to be built again for this: recipe generation 57.

## 0.31.6

**The autostart was being lost before anybody clicked anything.** Picking Steam
in Moonlight took twenty to thirty seconds for the first Big Picture of the day,
although Steam had been started at session start for exactly that reason. Two
things went wrong, and both are in the seats' own logs.

A gamescope from the session before answers for this one. gamescope keeps its
own session so that it does not die with sway, but its Wayland connection dies
anyway and it follows a few seconds later. In those few seconds the session
restarts, `polyseat-steam` runs as one of sway's first exec lines, `pgrep -x
gamescope-wl` finds the leftover still breathing, and the script decides there is
nothing to do. The leftover then dies and the seat has no Steam at all, so
whatever is picked first pays for building the pair. Seat vince, 07:33:49:
"gamescope is already running, so nothing was started", and the gamescope
actually running afterwards started at 07:35:55, when a client connected.

The same mistake made the retry believe it had succeeded. Seat joser, 07:33:18:
sway starts, "starting Steam in gamescope" in the same second, and twenty
seconds later "opening Big Picture" rather than "did not come up" - while the
gamescope in the process table was the old one and ours was already gone.

Age tells them apart, and it tells them apart exactly: a gamescope that existed
before this sway did cannot be nested in it. The guard now asks about this
session's gamescope, a leftover is taken away rather than waited for, and the
retry asks the same question.

**And the Big Picture request was dropped without anybody looking.** `steam
steam://open/bigpicture` writes into a pipe in the home directory, and a Steam
that is not listening on it yet does not queue what arrives, it loses it. The
script waited a fixed twenty seconds, asked once, and said "opening Big Picture"
whether or not anything had heard it; Steam's own log has nothing about that url.
So a seat sat there with Steam running, no window, and a log claiming success -
and the player watched Big Picture being built in front of them.

The window is the answer now, not the request. Big Picture is gamescope's only
window, so sway seeing one is proof it is up, and while sway sees none the
request is made again every five seconds. A run that finds a window already there
asks for nothing at all, which also keeps a url away from somebody who is
playing: a game under gamescope is that same window.

**What a seat start looks like now**, measured in seat vince with no client
connected: session start at 08:00:10, "starting Steam in gamescope at
1920x1080@60" at 08:00:11, "opening Big Picture" at 08:00:31, "Big Picture is up"
at 08:00:40. The screen was then changed to 2560x1440 underneath it, the way a
connecting client changes it, and the window and its contents followed - both
ways. Picking Steam in Moonlight, with the three commands run in Sunshine's own
order, took 30 ms and said "gamescope is already running and on screen, so
nothing was done".

Seats have to be built again for this: recipe generation 56.

## 0.31.5

**Closing Big Picture takes gamescope and Steam with it.** Big Picture is
gamescope's only window, so closing it ends gamescope, and gamescope takes its
child with it. gamescope says so itself:

    Error: xdg_backend: Failed to dispatch input thread queue: protocol error
    reaper: Parent of gamescopereaper was killed. Killing children.

Everything that closed Big Picture therefore left an empty workspace behind. A
player who picked Desktop and then Steam Big Picture switched to a black screen
and waited for the whole stack to be built - which is what was reported, twice,
as "I do not see Big Picture at all any more" and "the delay is still there".

So nothing closes Big Picture any more. The Desktop entry restarts the pair
instead, deliberately and in the background, through `polyseat-steam refresh`:
Steam is shut down, gamescope is waited out, and the pair is built again with
Big Picture open. It takes half a minute and the player spends it on the
desktop, where they just asked to be. That is still the way out of the "switch
to desktop" screen that Steam offers and cannot carry out.

**What a connection looks like now**, measured in a seat with the disconnected
state restored first and then the commands run in Sunshine's own order: 17 ms
for the commands, and one second later gamescope is on screen at the client's
2560x1440 with Big Picture already built.

**Seats have to be provisioned again**, generation 55.

## 0.31.4

**Picking Steam Big Picture put three to five seconds of the desktop on the
screen first.** Sunshine runs an entry's preparation commands in order, and the
stream is already running while it does. The switch to the workspace gamescope
is on stood last in that list, behind the resize, the framerate cap and the
launcher, so the player watched somebody else's desktop until it finally came
round.

The switch is now the first thing each of the two entries does. Everything that
follows is invisible, because it happens on the screen the player is already
looking at.

**Seats have to be provisioned again**, generation 54.

## 0.31.3

**Big Picture is built at session start, not when somebody asks for it.** A
Steam that is running is not a Big Picture that is ready: with `-silent` there
is no window at all until the first request, and building it is a few seconds
with the player already watching. That was the last of the wait the autostart
was supposed to remove, and it was reported as exactly that - "Steam is open
already, so why does this take a moment".

So `polyseat-steam` now ends with Big Picture open, at session start and every
other time it runs. Picking Steam Big Picture in Moonlight is then a workspace
switch and a raise. Verified after a session restart: gamescope up, Steam up and
the window already titled Big-Picture-Modus, with nobody having asked.

It costs memory, and the number is known: 1316 MB summed PSS with Big Picture
open against 732 MB without, measured in this seat. On a machine with 32 GB that
is a trade worth making for a seat whose purpose is to be picked up and used.

**Seats have to be provisioned again**, generation 53. An application list that
still says `polyseat-steam bigpicture` keeps working in the meantime; the
argument is accepted and ignored.

## 0.31.2

**The Moonlight entry could start a Steam of its own, and the one it started was
outside gamescope.** `steam steam://open/bigpicture` does not only open Big
Picture: with no Steam running it starts one. Together with 0.30.1, which closed
Big Picture when a stream ended and took Steam and gamescope down with it, every
connection went like this:

    Undo:     setsid steam steam://close/bigpicture     <- Steam and gamescope gone
    Do:       polyseat-workspace 2
    Spawning: setsid steam steam://open/bigpicture      <- a cold Steam, outside gamescope

What arrives on the television is the pair of symptoms this release series
exists to remove: a wait, because Big Picture has to be built from nothing, and
Big Picture in the corner, because outside gamescope the old scaling race is
back. It was reported twice as exactly that before the log named `steam.sh` as
the parent of the Steam that was running.

So the entry cannot start Steam any more. It runs `polyseat-steam bigpicture`,
which makes sure the pair is up - starting it, or closing a Steam that is in the
wrong place first - and only then asks for the window. Confirmed against a seat
in the broken state: Steam outside, no gamescope, one call, and Big Picture came
back filling a 2560x1440 screen.

**And a stream ending no longer closes Big Picture.** That was 0.30.1's way out
of a screen nobody can leave, and it cost more than it bought. The way out is
still the Desktop entry, which closes it, and picking Steam Big Picture
afterwards now puts the whole arrangement back rather than half of it.

**Seats have to be provisioned again**, generation 52.

## 0.31.1

**A session restart left Steam outside gamescope, which is the one place the
in-game overlay does not work.** gamescope is started with `setsid`, so it has a
session of its own and does not die with sway - but its Wayland connection does.
A session restart therefore took gamescope with it and left Steam behind,
detached, talking to whatever X server it could find. The guard in
`polyseat-steam` then asked "is Steam running", found one, and did nothing:

    polyseat-steam: Steam is already running, so nothing was started

What was left is exactly the arrangement 0.30.0 exists to avoid. Reported from a
television as the two old symptoms at once, Big Picture in the corner and a
stuttering overlay, which is what they always were.

So gamescope decides now, not Steam. A gamescope that is there means there is
nothing to do; a Steam without one is closed and started again inside one.
Verified across three session restarts in a row.

Two things came with it. The script waits for the session to have an output
before starting gamescope, because a gamescope started too early dies and leaves
that same silent mess behind. And it looks again twenty seconds later: if
gamescope is not there, it says so, names its log and tries once more.

**gamescope's own output is kept**, overwritten on every start, at
`~/.local/share/polyseat/gamescope.log` in the seat. It is the only log in this
chain that belongs to us, and its absence cost two rounds of guessing in one
morning.

**Seats have to be provisioned again**, generation 51.

## 0.31.0

**A seat takes the host's clock, the way it already takes its language and its
keyboard.** A plain Arch image has no `/etc/localtime` at all, so every seat has
run on UTC since the first one. On a machine two hours off that shows: the clock
in the corner of Big Picture is simply wrong, so is every timestamp a game or a
log in the seat writes, and reading a seat's log against the host's clock cost
an evening once.

Read from the `/etc/localtime` symlink, which is where timedatectl and every
distribution's installer put the answer, and written into the seat as the same
symlink plus `/etc/timezone` for the handful of tools that still read the file.
UTC is not copied, because that is what a seat already has. Confirmed in a seat:
the clock in Big Picture read 05:48 against the host's 05:48, where it had read
03:48 before.

glibc reads the zone once per process, so what is already running keeps the old
one. The session is restarted at the end of provisioning, which is what the
clock hangs off.

**Seats have to be provisioned again**, generation 50.

## 0.30.1

**Big Picture can be left again.** gamescope's Steam integration makes Steam
believe it sits in a session, so Big Picture offers "switch to desktop". Steam
answers that with `CSteamOSManager_SwitchToDesktop_Request`, and its own client
carries the string `Method SwitchToDesktop() not implemented.` - on anything
that is not SteamOS the request is never answered and the interface waits on
that screen for ever. Leaving it took a seat restart.

So picking "Desktop" in Moonlight now closes Big Picture, and picking "Steam Big
Picture" opens it again. That pair of buttons is what somebody stuck on that
screen reaches for anyway, and it was confirmed against a stuck one: the close
still gets through and what comes back is clean. The stream ending closes it
too, so a screen somebody got stuck on never survives into the next session.

The price is that returning to Big Picture rebuilds it, five to ten seconds with
a warm Steam, where 0.30.0 left it open and instant. A screen nobody can leave
is worse than a wait everybody can see.

**Seats do not have to be provisioned again.** The application list is written
by the daemon on its own, so restarting it is the whole of it, and updating from
the interface does that. The recipe is still at generation 49.

## 0.30.0

**Steam runs in gamescope, and the in-game overlay works.**

It never did in a seat. Steam hands the overlay to a game through its own
compositor, that compositor needs `GLX_EXT_texture_from_pixmap`, and NVIDIA's
GLX client does not offer that extension against an X server it did not write.
Xwayland is exactly that, so Steam says so and falls back to pushing a screen
sized texture through main memory once per frame:

    Error: ThreadInit: GLX_EXT_texture_from_pixmap extension unavailable
    Error: Run: failed to initialize GL thread
    SP BPM_uid0: Failed to create output window. Falling back to system composer

What that costs was measured rather than guessed. The overlay's own page renders
at 60 fps, read from inside it through Steam's CEF debugging port, and the
player sees one or two. The game is untouched the whole time: 1680 and 2041
consecutive frames at 16.7 ms with no outlier above 20. So nothing about the
framerate cap, the present mode, the resolution or the resize on connect was
ever the cause, and every one of them was tried and excluded.

In gamescope that path does not exist. It is also not a workaround: gamescope is
what a Steam Deck runs, so Steam and its overlay inside it is the one
arrangement Valve actually tests. `-e` is what turns that integration on, and
without it the overlay is not merely slow, it never appears at all.

**The screen still follows the client.** gamescope is started at the size the
seat's output has and follows the window afterwards, so `polyseat-resize` keeps
working as it did: connect at 4K and the seat renders at 4K, connect at 1080p
and it renders at 1080p. Confirmed by changing the output underneath a running
gamescope.

**The desktop is still there.** gamescope is fullscreen for as long as it
exists, so it gets a workspace of its own and the two Moonlight entries switch
between them. "Steam Big Picture" goes to gamescope, "Desktop" back to the
terminal, the launcher grid, Firefox and Lutris.

**Seats have to be provisioned again**, generation 49.

- **`polyseat-bigpicture` is no longer started.** It fought Steam's window into
  fullscreen and corrected the one scaling question Steam asks, which is what
  0.23.0 was about. Inside gamescope neither is needed, because gamescope hands
  Steam a screen of exactly the right size. The script and its watcher are still
  installed, unused, until gamescope has proven itself over more than one
  evening.

- **Big Picture is no longer closed when a stream ends.** Reopening it is free
  once Steam is warm, and leaving it open means the next player lands in it
  rather than watching it build itself.

- **`polyseat-workspace` is a new script in the seat**, because a `sh -c '...'`
  in an application entry does not work: Sunshine takes the command apart
  itself and never hands a shell the quotes, so the switch arrived as loose
  words and silently did nothing. The same lesson `polyseat-capped` already
  carried.

- **Steam is started silently, not with `-gamepadui`.** That flag is the Deck's
  session mode, where "switch to desktop" sends
  `CSteamOSManager_SwitchToDesktop_Request` to a SteamOS service. There is none
  here, so the request never answers and Big Picture hangs on that screen. The
  overlay works because of gamescope, not because of that flag.

- **gamescope runs on its Wayland backend.** With `DISPLAY` set it picks X11 and
  its window in the session carries a class and no app_id, which is why the rule
  `for_window [app_id="^gamescope$"]` that this session configuration has
  shipped since the beginning had never once matched. As a Wayland window it
  matches, the workspace assignment works, and it is one X server less in the
  chain.

## 0.29.1

**The autostarted Steam of 0.29.0 was starting games without the framerate
cap.** The cap reaches a game by inheritance and by nothing else: Sunshine sets
`MANGOHUD` and the preload on what it launches, Steam used to be one of those,
and every game Steam started was a grandchild that inherited both. A Steam
started by the session has neither, so from the moment the autostart landed,
every game launched out of it rendered uncapped.

Nothing says so when it happens. The cap has no log line, and the only symptom
is that Steam's own performance counter stops reading 60. It went unnoticed for
an afternoon here and was found by asking why a MangoHud setting had no effect.
`polyseat-steam` now starts Steam through `polyseat-capped`, which is where
those two variables already live, and a test holds the two files to it.

**And the limiter waits early again.** 0.29.0 changed it to `late` on the
theory that a budget computed before the work is what made the in-game Steam
overlay stutter. The theory was good and it was wrong: the overlay stutters
just as badly in a seat where MangoHud is not loaded at all, which is precisely
what the bug above had produced. So the cap is not the cause, `early` comes
back, and the frame of latency it was costing is not paid for nothing.

**The in-game overlay stutter is still open.** What is known: it is a wait
rather than a shortage, the card sits far below what it can do while the
overlay is open, and it flips between one game start and the next with nothing
changed. It is not the resolution, not the resize on connect, not the present
mode, not the preloaded overlay hook, not the web view setting and not the cap.
There is now an objective test for it, which is the useful part: with the
overlay open a healthy run adds 7 to 9 points of GPU utilisation over the
closed baseline and a stuttering one adds 4, and Steam's own log says to the
second when the overlay was opened.

**Seats have to be provisioned again**, generation 48: two of the scripts in
the seat changed.

## 0.29.0

**Steam is started with the session, and the daemon is allowed to close an idle
one.** The two belong together: the first is what takes the wait off the player,
the second is what stops that wait being paid for with settings that quietly
stop being applied.

The wait was real and measured here: a cold Steam in a seat takes 15 to 25
seconds before it shows anything, and those seconds were spent in front of
somebody who had just picked a game. It was only ever paid once per seat boot,
because Steam outlives the stream that started it - the Big Picture entry closes
Big Picture and not the client - so this moves that one wait off the player and
on to the boot.

Silently, and not into Big Picture. Summed PSS in two seats on this machine:
`steam -silent` is 16 processes and 732 MB, Steam with Big Picture open is 18
and 1324 MB, and Big Picture also renders its interface for as long as it is
open, which in an autostarted seat is for as long as the host is on.

What made this more than a convenience is the other half. Three steps change
things Steam has already read - the default Proton, a compatibility tool's
manifest, a tool being taken away - and all three gave up when Steam was
running, because Steam keeps `config.vdf` in memory and writes the whole of it
out when it exits, so an edit made underneath it is undone rather than ignored.
With Steam outliving every stream, that gate was already closed on any seat that
had been played in since it started. Autostart would have closed it for good.
So the daemon now asks Steam to leave, with `steam -shutdown`, when nobody is
streaming and nothing in the seat still has the library open, does its work, and
starts a silent one again afterwards.

**Seats have to be provisioned again**, generation 47: the session configuration
and one new script in the seat.

- **The in-game Steam overlay no longer turns a game into a slideshow.** The
  framerate limiter waits after the frame rather than before it,
  `fps_limit_method=late` where this asked for `early`.

  "early" budgets a frame from the moment the last one was presented, which
  hands the stream a fresher picture and is why it was chosen. The overlay is a
  fixed extra cost per frame, a budget computed before the work cannot absorb
  it, and a missed budget costs the whole frame: 60 becomes 30, felt as a
  stutter rather than as a slowdown. The tell, and the reason this hid for a
  whole evening behind Steam's settings, is that the card does *less* work
  while the overlay is open. Utilisation over each window, labelled by Steam's
  own log, in one seat on one evening:

      early, overlay open      +4 points over the closed baseline
      no cap at all            +7
      late, overlay open       +9

  The cost is up to one frame interval of latency, 17 ms at 60 fps, paid
  always. It buys a menu that works whenever it is opened.

- **`polyseat-steam` starts it.** One script, used by the session and by the
  daemon, so the two cannot come to different conclusions about what a started
  Steam is. It does nothing when there is already one running.

- **A pointer nobody is using disappears after ten seconds.** `hide_cursor` in
  the session configuration. The pointer in a seat is Sunshine's virtual one or
  the gamepad helper's, and both leave it standing where they stopped; wlroots
  draws it into the very picture Sunshine captures, so it stayed on the
  television until somebody moved a mouse and clicked. Confirmed on a 4K stream
  out of a seat here.

- **A game that outlived its stream stops the shutdown.** A stream that ends
  leaves the game running on purpose, so that picking it again comes back to it.
  The same probe the library uses answers whether anything in the seat still has
  those files open, and Steam is left alone when it does.

## 0.28.2

**Every minute, in every running seat, the daemon started Lutris to ask what it
has installed, threw the answer away and asked again.** The guard against
exactly that was written in 0.13.1 and has been in the source ever since; it was
simply never reached. Lutris prints its log and its document to the same stream
and does not stop at the closing bracket - "Shutting down Lutris" comes after it
- and `json.Unmarshal` refuses anything that follows the value it was given. So
every listing failed to parse, the failure was returned as "this seat has no
Lutris games" rather than as a read that did not work, and nothing was
remembered, logged or shown.

Starting Lutris is not a cheap question. It is a GTK application that probes the
card with glxinfo and vulkaninfo on the way up, and every compositor sharing
that card - the host's and every seat's - stops drawing for about a second while
those contexts are made. That is the stutter people have been feeling on a one
minute timer, and it is the same cause as 0.13.1, reached through a different
door.

**Seats do not have to be built again.** The recipe is still at generation 46.
The daemon is what changed, so a restart is the whole of it, and updating from
the interface does that.

- **The listing is decoded rather than unmarshalled.** A `Decoder` reads one
  value and leaves the rest of the stream where it is, which is the shape of
  this output: a document with a log wrapped around it.

- **The document is looked for at the start of a line.** The first `[` anywhere
  would do until the day a log line holds one, and what surrounds the document
  is prose written for people to read.

- **Output that genuinely cannot be read is now an error**, which
  `installedGames` already logs into the seat. Answering "no games" to a failed
  read is what let this sit through several releases with nothing in the journal
  to find.

- **Lutris games reach Moonlight's list.** Not a change so much as the first
  time it has worked: the list is built from the listing that never parsed, so
  since 0.1.0, where the listing was added, every seat has offered Lutris the
  launcher and never a game installed in it.

**What is proven and what is not.** The cost was measured on this machine before
anything was touched: three minutes of process sampling caught five `lutris
--list-games` runs and five `vulkaninfo` runs, alternating between the two
running seats, and `apps.json` in both seats held the launcher and not the game.
The fix was proven against the seat it was found in - the real output of that
command, taken from a running seat and put through the built code, comes back as
the game with its `rungameid` - and that same output, log lines and all, is what
the test uses. What has not been watched yet is an hour of a daemon carrying
this: that the asking stops rather than merely succeeding is what the memory
does, and the memory has its own tests but has never been seen idle on hardware.

## 0.28.1

**A seat's management interface can be there and still be useless, and the
daemon took its presence for the answer.** 0.19.0 taught it to arrange `eth0`
itself rather than assume the host's default profile had, and that judgement
looked at the device without asking what the device could deliver. One shape got
past it: a managed bridge with no address of its own. The seat then holds
`eth0`, Incus reports no address on it, and the pairing panel says so while the
seat streams perfectly over the interface that works. Reported twice by the same
person, once before that fix and once after it.

**Seats do not have to be built again.** The recipe is still at generation 46.
An existing seat is repaired by stopping and starting it, which is when the
daemon writes that interface.

- **A managed bridge is a management path only when it hands out addresses.**
  `ipv4.address` unset or `none` means no dnsmasq on it, and `ipv4.dhcp=false`
  says the same thing differently; either way a seat on it comes up with the
  interface present and empty. `managementBridge` already refused to pick such a
  bridge when it chose one itself. The rule was simply never applied to an
  `eth0` somebody else's profile had already written, which is the only `eth0`
  this daemon did not choose.

- **And when `eth0` has no address anyway, the daemon talks to the seat on its
  LAN address.** Allowed exactly when that interface is a port on a bridge: the
  host and the seat are then two devices on one segment by the owner's own
  decision, which is what the "reaches the host" checkbox means, and the address
  Moonlight reaches the seat by reaches it from here too. Never on a macvlan,
  isolated seat or not, because that interface cannot talk to its own host by
  design and dialling it would hang rather than fail.

  Nothing is written for this. A pairing request is a read of the seat, and
  hotplugging an interface onto a container somebody is playing on because a
  page was opened is not a repair, it is a surprise. Arranging `eth0` properly
  is still attempted on every build and every start; this is what keeps the
  panel working on a host where that arrangement does not take.

- **The error when there is no path at all now says why the LAN address was not
  used.** That reason is always the same one - the seat's own interface is a
  macvlan - and it has two causes worth telling apart: "reaches the host" turned
  off for this seat, or a host whose uplink is not a bridge.

- **A seat that comes up without `eth0` and does not need it says so plainly.**
  The start used to log that no device can be paired from the page, which is now
  untrue on a bridged host; it names the interface it will use instead.

- **`sudo polyseatd -report` says which interface each running seat is paired
  over**, beside the addresses it already printed. The addresses alone never
  answered the question these reports turn on, which is whether pairing from the
  page can work at all, and the rule that answers it is now one function the
  report and the panel both read.

**What is proven and what is not.** The bridge with no address was reproduced
here and repaired: a throwaway container on `incus network create polytest0
ipv4.address=none` held an `eth0` with no address, the daemon left it alone
before this and moves it to `incusbr0` after it, where it takes a lease. That
the LAN path works was measured on this machine against a running seat, where
Sunshine's API answers on both of that seat's addresses. What has not been seen
is the fallback being the only way in, because no host here is arranged that
way.

## 0.28.0

**A game installed on this machine now reaches the seats, and one installed in a
seat can be started here.** The pool has had two halves since Steam stopped
being the only launcher, and the host was a member of one of them.

- **The host has a shared folder**, at `~/Games/shared` below whoever owns the
  library the pool gives Steam titles to. `Member.Folders` said the situation in
  as many words before this: "a seat gets one from the provisioner; the host has
  no equivalent place". Both directions work from it, so a folder game installed
  here reaches every seat and one installed in a seat turns up here.

  The switch is the directory existing. Making it turns the host on and removing
  it turns it off, which beats a setting somebody has to find; the daemon never
  creates it, for the same reason it never creates anything else inside
  somebody's own library. The shape matches a seat on purpose: a seat's Lutris
  has `game_path` at `/home/player/games` with `shared/` beneath it, so the
  host's wants `~/Games`, which is where Lutris installs by default anyway.

- **A folder may carry `polyseat-setup.sh`, and it is run where the folder
  lands.** Inside the container as the player for a seat, as the library's owner
  for the host, never as root.

  This is the step the Steam half gets for free: an `appmanifest` travels inside
  the library folder and Steam reads the library itself. Lutris has nothing of
  the kind - its registry is a row in that machine's `pga.db` and a YAML beside
  it, and a host install names a runner under `~/.local/share/lutris/runners`
  that no seat has - so without this a game that arrives is files nothing in
  that member's launcher knows about.

  It is not a manifest. The daemon reads nothing out of the script and has no
  opinion about which launcher it speaks to. It runs again on every update, so
  these have to be safe to run twice, and a failure goes to that member's log
  and stops nothing else, because the files arrived either way.

- **The library sync no longer holds its lock while that happens.** One of these
  scripts is minutes of work - the first run of the folder this came from builds
  a wine prefix - and the lock is a promise that two clones will not run into
  each other, not a promise to hold the interface up meanwhile.

Two bugs found on the way, both in code this release then depends on. The host's
`Updatable` governs both halves and was computed from the Steam library alone,
so the daemon would have asked whether anybody was using Steam and then replaced
a folder game running out of the other directory on the strength of that answer.
And `hostIdle` built its search as `dir + "/"`, so an empty path became `/`,
which every process on the machine matches: a host that sat out the folder half
would have been reported busy forever and never received a title again.

**What is proven and what is not.** Both halves were run on this machine: a
folder game reached `~/Games/shared` by reflink, its setup registered it in this
machine's Lutris, and it was started here; the same folder's scripts were then
run in both seats and the game started there too. What has not been watched from
end to end is the daemon doing the running by itself, because that wants a build
of this release installed on a host with a seat that has never seen the folder.

## 0.27.0

**The stream stuttered for a few seconds at a time, and the game was fine.**
Sunshine's capture and encode threads ran below everything they have to keep
pace with, including the compositor they capture from. Nothing failed and
nothing was logged as an error; the warning that says so has been in every
session log since the first seat.

**Seats have to be built again.** The recipe is at generation 46, so every seat
is marked stale and wants provisioning. A few minutes per seat.

- **Sunshine may now lower its own threads.** It asks for nice -10 on the
  threads that take the frame off the compositor and nice -15 on the ones that
  hand it to NVENC, and in a seat it was refused every time:

      Warning: setpriority failed for nice -10: Keine Berechtigung
      Warning: setpriority failed for nice -15: Keine Berechtigung

  `RLIMIT_NICE` defaults to 0 in a container, and it is a floor written upside
  down: the lowest nice a process may set is `20 - rlim_cur`, so 0 forbids
  negative values outright. `limits.kernel.nice=40` is the other end. Sunshine
  then decides per thread, which is the part no single setting can do.

  What made it matter is that the priorities around Sunshine are not neutral.
  `ananicy-cpp` on the host matches processes by name and does not stop at the
  container boundary, so on a CachyOS host a seat came out ordered like this,
  measured in a seat here:

      sway         -12   LowLatency_RT
      wineserver   -12   LowLatency_RT
      the game      -5   Game
      sunshine       0   no rule exists

  While the machine has headroom nothing shows. When a scene turns expensive
  the capture threads lose the CPU to a game seven steps above them, frames
  leave late, and the client sees a stutter that no frametime graph inside the
  seat will ever explain. A rule on the host fixes it too and is worth having;
  this is here so that a seat does not depend on the host having one.

- **A seat with a session in it can be restarted at all.** Provisioning reached
  for one Incus restart with a ninety second timeout, and on a running seat
  that call does not succeed. Measured here: ninety seconds was not enough, a
  hundred and fifty were not either, and both attempts left the container
  stopped rather than running, so the caller got an error and a seat that was
  no longer there. The container's systemd waits out its own stop jobs for the
  lingering user manager, which is the session. With Sway asked to leave first
  the same container went down in 1.1 seconds.

  The restart is now stop-then-start, the session first and a kill to fall back
  on, which is what `haltContainer` has always done for the daemon's own stops.
  `Restart` is gone from the Incus client rather than left there to be reached
  for again: it has no force, which is exactly why the failed attempts left a
  seat that was not running.

  This matters for this release in particular, because the key above is applied
  by the step that performs that restart.

**What is proven and what is not.** Both halves were measured on this machine,
in both seats: `RLIMIT_NICE` arrives as 40, Sunshine sits at -12 with a host
rule in place, and the stop sequence is the 1.1 seconds above against the two
timeouts before it. That the stutter itself is gone has not been confirmed by
playing, only that what caused the encoder to be late is no longer there.

## 0.26.0

**Games in a seat never offered DLSS.** Of the whole NVIDIA driver, exactly
one library did not arrive, and the Windows half of NGX was never going to
arrive at all. Nothing failed and nothing was logged: a missing option is not
an error anywhere, which is why it took somebody noticing it was not in the
menu.

**Seats have to be built again.** The recipe is at generation 45, so every
seat is marked stale and wants provisioning. A few minutes per seat.

- **The driver's NGX libraries are carried into the seat.** Measured on this
  machine, the difference between what `nvidia-container-cli list --libraries`
  names and what arrives in a seat is `libnvidia-ngx.so` and nothing else.
  Raytracing is there, NVML is there, all of it is there except the one file
  DLSS needs. `nvidia.driver.capabilities` is already `all` and the list even
  names the library; it still does not land.

  The Windows half is not a library and was never a candidate for injection.
  The driver ships `nvngx.dll` and `_nvngx.dll` for wine, and Proton finds
  them by a rule of its own: it asks the loader where `libGLX_nvidia` came
  from and looks for `nvidia/wine` beside it. In a seat that directory did not
  exist, so Proton copied nothing into the prefix, DXVK-NVAPI found no NGX,
  and the game drew its settings menu without the option.

  Both halves are copied from the host rather than installed from a package,
  for the reason the Vulkan manifest already is: they belong to the running
  driver, and copying them again when the seat is provisioned keeps them in
  step with it. Where Proton will look is asked of the seat rather than
  assumed, because it is the seat's loader that answers the same question
  later, and a seat with no NVIDIA library answers with nothing rather than
  with a path built from an empty string.

  **What is proven and what is not.** Proton's own discovery rule is satisfied
  in a seat here, checked by running that rule: it resolves `libGLX_nvidia` to
  `/usr/lib`, looks in `/usr/lib/nvidia/wine`, and finds `nvngx.dll`. That the
  option then appears in a particular game's settings has not been checked
  against a game that has one.

## 0.25.0

**Two people playing the same game in two seats overwrote each other's
saves.** Installing a Windows game through a launcher puts its wine prefix in
the shared folder, the prefix is where the saves live, and the pool replaces a
game folder wholesale when it carries a newer copy across. The one who played
last won.

**Seats have to be built again.** The recipe is at generation 44, so every
seat is marked stale and wants provisioning. A few minutes per seat. Only the
note in `shared/README.txt` changes; the repair itself is in the daemon and
works as soon as it is installed.

- **The part of a wine prefix where saves live belongs to the seat.** The
  Steam half of the library already promises this and gets it from Steam's
  layout: game files are in `common/<game>`, the Proton prefix is in
  `compatdata/` next to it, and taking only the first leaves the second
  behind. `docs/architecture.md` says so and a test asserts that no prefix
  ever reaches the pool. The folder half had no such layout and, it turns out,
  no such promise kept.

  A seat's Lutris installs into `shared/` by default, which is deliberate and
  is what makes "install a game and it appears in the other seats" true. It
  also means the prefix arrives in the shared tree. So playing rewrote it,
  which made the folder a new version, which copied several gigabytes to the
  other seat because somebody saved; and the next update to the game replaced
  the other seat's prefix along with it.

  The prefix cannot simply be skipped the way `compatdata/` is. A Lutris
  installer sets the prefix to `$GAMEDIR`, so the prefix root and the game
  root are one directory and the game files sit in `drive_c/Program Files`:
  skipping the prefix would skip the game. The line is drawn one level further
  in, at `drive_c/users`, which is where wine keeps Documents, AppData and
  Saved Games and therefore what the person playing made. Everything else in
  the prefix is the install and is still shared, including the registry that
  knows what was installed.

  That directory is now left out of the measurement that decides a folder's
  version, so an evening at a game is not a new version of it. And a clone
  leaves it alone: the destination's own is carried across the swap by a
  rename rather than replaced, so the saves are never copied and never
  rewritten however large they have got.

  A seat that has never seen the game is given the one that came with it,
  rather than nothing, so that a game keeping data files rather than saves
  under `drive_c/users` is playable there at all. The cost of that choice is
  that the first copy carries whatever the installing seat had.

  **What this does not cover** is a game that saves into its own installation
  directory, as titles from before the prefix convention do. Nothing can,
  without knowing that particular game, which is the manifest this design
  deliberately does not have.

## 0.24.1

**The language arrived in the file and not in the session.** 0.24.0 gave a
seat the host's locale and, on a seat that was already running, left it
looking like it had done nothing at all.

**Seats do not have to be built again.** The recipe is still at generation
43. A seat that took 0.24.0 already has the right `/etc/locale.conf` and the
right sway config; what was stale is the environment of a process that is
still running, and provisioning it again is not what fixes that. Installing
this and letting the seat restart its session is.

- **The player's systemd is told the language too.** Writing
  `/etc/locale.conf` decides what a process started from then on inherits.
  The user manager is not such a process: it keeps the environment it was
  started with, and on a seat that has been up since before the locale step
  ran, that environment is the old one. The session is restarted at the end
  of provisioning and inherits from it, so it comes back in the old language,
  which reads as the setting not working. Observed on both seats here:
  `locale.conf` said `de_DE.UTF-8` and the sway in front of it still said
  `C.UTF-8`.

  The value now goes into the user manager before the session is restarted.
  That call is allowed to fail: a seat being built for the first time has no
  player logged in to have a manager, and such a seat has nothing running to
  be in the wrong language, because its manager reads the file when it
  starts.

## 0.24.0

**A seat never took anything from the machine it runs on but its hardware.**
Not its language and not its keyboard layout, so a German host handed out
seats that answered in English and put a US layout under every key. Both come
from the host now, and a bug found on the way out stops the shared library
carrying a folder back and forth forever.

**Seats have to be built again.** The recipe is at generation 43, so every
seat is marked stale and wants provisioning. A few minutes per seat.

- **The seat takes the host's language.** A seat is built from a plain Arch
  image, and a plain Arch image has no locale: systemd falls back to
  `C.UTF-8`. Steam and the launcher come up in English, and so does every
  Windows title in the seat, because wine reads the Unix locale to decide what
  `GetUserDefaultUILanguage` answers and a game that ships fifteen
  translations picks by that alone. The new `locale` step reads `LANG` out of
  the host's `/etc/locale.conf`, generates that locale in the seat and writes
  the seat's own `locale.conf`.

  Read from the file rather than from the daemon's environment, because
  polyseatd is a system service: its `LANG` is whatever systemd started it
  with, not what the person sitting at this machine chose. `C`, `POSIX` and
  `C.*` are the absence of a locale rather than a choice and are not copied.

  Two things are worth knowing about when it takes effect. A running session
  keeps the environment it started with, so the language arrives when the
  session next starts. And wine writes a prefix's idea of the locale when the
  prefix is updated, not on every run, so a prefix built before the seat had a
  language keeps answering with the old one until `wineboot -u` is run in it.

- **The seat takes the host's keyboard.** xkb's default is `us`, so signing in
  to a store from a seat meant hunting for `y` and `z`. The layout, variant,
  model and options come out of the host's `/etc/vconsole.conf`, which is
  where `systemd-localed` keeps them, and become an `input *` block in the
  seat's sway config. `KEYMAP` is deliberately ignored: that one is the
  console keymap and a container has no console to apply it to.

  A host that never set a layout gets no block at all rather than an explicit
  `us`, so sway keeps its own default instead of being handed a guess. A
  layout is also required before a variant, a model or an option is carried:
  half a keyboard would replace the default with something incomplete.

  These values are written into a config file that is read line by line, so
  they are checked before they go in. A value carrying a newline or a brace
  would not be a bad layout, it would be a sway directive somebody else wrote.

- **A cloned symlink gets its own timestamp back.** `Clone` restored the
  modification time of every file and every directory it copied, and of no
  symlink. A folder's version in the pool is the newest timestamp anywhere
  inside it and `measure` stats symlinks along with the rest, so a copy
  containing a single symlink always measured newer than the original it was
  made from. The pool then handed the folder back and forth for as long as it
  ran: the seat that had just been written from the pool immediately looked
  like the one holding the newer copy, was taken back into the pool, and was
  written out over the other seat again a minute later.

  This is the failure the times are preserved to prevent, described in
  [docs/architecture.md](docs/architecture.md) as two copies carrying each
  other back and forth forever. It was closed for files and directories and
  open for symlinks.

  It surfaced putting a game into `shared/` whose writable state has to stay
  per seat, which is a symlink out of the tree and therefore the first folder
  in this library to contain one. What it looked like was not an error
  anywhere: files written into the shared folder were simply gone a few
  minutes later, in every seat at once.

  `os.Chtimes` was not an option and is the reason this was missed. It follows
  the link, so it would have stamped the target, and for a link pointing out
  of the pool the target is not the pool's to touch. `utimensat` with
  `AT_SYMLINK_NOFOLLOW` is the one that does not follow.

## 0.23.0

**The small picture in the corner was still there in 0.22.0**, reported from
the same couch with the same photograph. The repair in 0.22.0 was right. What
was wrong was the thing that decided whether to run it: it read the screen with
grim, and in that seat it could not, and said nothing about it.

**Seats have to be built again.** The recipe is at generation 42, so every seat
is marked stale and wants provisioning. A few minutes per seat.

- **What Big Picture does is scaling, not resizing.** "Steam paints the size
  the window had when it was mapped" is what 0.22.0 said and it is not what
  happens. Big Picture is a fixed 1280x800 interface, created hidden, at that
  size and at no position at all. When Steam shows it, it asks once how big the
  window has become and scales to that, and it never asks again:

      Created window: size: 1280,800 pos: 805240832,805240832
      WasHidden 1: (0, 0) 1280x800
      ThreadSetForceDeviceScaleFactors 1.000000 * 1.000000 = 1.000000
      WasHidden 0: (0, 0) 1280x800
      ThreadSetForceDeviceScaleFactors 1.000000 * 1.423025 = 1.420000

  The last line is sway having made the window fullscreen before Steam asked.
  Without it, a 1280x800 interface is drawn at scale one into a window that
  owns the whole screen.

- **Which of the two happens is a race.** sway's rule can only fire once the
  window is mapped and titled; Steam's one question comes when it likes. Nine
  starts in one seat on one day, each matched by process id to the Steam that
  opened it:

      into a client that was already running    4 starts, 4 came up right
      starting a client of its own              5 starts, 1 came up right

  which is why restarting Big Picture looks like a cure. An earlier draft of
  this release did exactly that and repaired only cold starts. It is not wrong
  about the odds, but it is a guess about a race standing in for a number that
  can be read, and four warm starts is not a promise.

- **So Steam is asked what it thinks, instead of the screen being
  photographed.** The factor for a window of w by h has to be
  sqrt(w/1280 * h/800), which is 1.423025 for 1920x1080 and 1.627852 for
  2250x1206, both exact to six places against what the seats wrote down. If the
  factor is right, nothing happens at all and nobody sees a flicker. If it is
  wrong, Big Picture is taken off fullscreen and put back, which is the change
  of size Steam does react to, and then the factor is read again to see whether
  it helped. Two tries, and then it says which number it is stuck at.

- **A Steam that says nothing is not a Steam that is wrong.** It gets one
  off-and-on, done blind, and a line in the journal saying so. That is the one
  thing 0.22.0 had backwards: it could not read the screen, called that
  "nothing painted yet", and waited it out for two minutes in silence.

- **The screenshot is gone, and with it two silent wrong answers**, both
  measured in the seat that kept reporting the bug:

      grim:      2250 wide, stride 6752, "Invalid stride", no picture at all
      threshold: the seat's own background #1b2430 reads 48, FAINT was 8

  A width that is not a multiple of four cannot be photographed at all in these
  seats, and the phone on the couch asks for 2250x1206. The second needs no
  unusual width: a fullscreen window that has not painted yet shows the seat's
  background, which is brighter than the threshold for "somebody has drawn
  here", so the verdict came back as "it fills the screen, leave it alone" and
  that window was never looked at again. Run against a live seat, the 0.22.0
  function said `False` to a screen that was 92 percent wallpaper.

- **polyseat-bigpicture-watch is two hundred lines smaller** and does only what
  it was written for: putting Big Picture back when a game that took the screen
  from it ends. grim is no longer named in the seat's package list, and the
  stride finding is written down in polyseat-resize rather than acted on, since
  nothing in a seat needs a screenshot now.

## 0.22.0

**Big Picture came up as a small picture in the corner of a black screen, and
came back as a window after a game.** Both reported from the couch with a
photograph, both in the helper that was written for the second of them, and
neither of them a Steam problem.

**Seats have to be built again.** The recipe is at generation 41, so every seat
is marked stale and wants provisioning. That is what puts the new watcher in it
and adds the one package it needs. A few minutes per seat.

- **A picture in the corner is not a window that failed to go fullscreen**, and
  everything here had been written as though it were. The numbers from the seat
  say it plainly: a container of 3840x2160, a window mapped at 1280x800, every
  pixel outside that corner exactly black, and `fullscreen_mode` set to 1. So
  the rule in the sway configuration had done its work, the launcher saw
  fullscreen and stopped insisting, and the watcher had nothing to react to,
  while the player looked at a ninth of a screen.

- **Steam paints the size the window had when it was mapped.** On a cold start
  the window is mapped at Steam's own 1280x800 and the rule fullscreens it
  before the Steam UI process is running; what finally paints keeps the old
  size. Asking sway for fullscreen a second time, once that process is alive,
  is a configure Steam does react to: one off-and-on and the picture fills the
  screen. It is what a player does by hand when they restart Big Picture and it
  "fixes itself", which is what made this look like Steam's bug.

- **Nothing in sway says what a client painted, so the screen is asked.** Four
  points of it, through grim: one inside the corner Steam would have drawn in
  and three outside, and only the exact black of a surface nobody painted
  counts as outside. A screen with nothing on it yet is not an answer either
  way, because that is the first half minute of a cold Steam and answering "it
  fills the screen" there would mean never looking again. `grim` is named in
  the package list now rather than left to arrive as the desktop portal's
  dependency.

- **Only Big Picture is remembered as the window that lost the screen.** A game
  hands fullscreen between its own windows, and the version that remembered
  whichever window it saw lose it spent that memory on the game. The seat's
  journal says so in one line, `put window 21 back to fullscreen`, where 21 was
  a window of Forza Horizon 6 and Big Picture sat tiled behind it the whole
  time.

- **Every window that takes the screen afterwards is remembered, not only the
  first.** A game is often two: a launcher that goes fullscreen and the game
  that takes it from the launcher. The launcher closing used to count as the
  game ending, which pulled the player out of a game they were playing and left
  nothing for when the game really ended, so Big Picture stayed a window next to
  the welcome terminal. It is put back when the last of them is gone.

- **And the tree is read before the screen is taken from anybody**: still
  there, still Big Picture, still windowed, and nothing else holding fullscreen.
  The bookkeeping can only be as right as the events it saw, and taking the
  screen away from a game somebody is playing is worse than the bug it is here
  to fix.

## 0.21.0

**The games in the seat's own launcher wear icons rather than box art.** That
grid draws every entry as a square icon of a fixed size, and every game entry
Polyseat wrote named the card drawn for Moonlight, six hundred by nine hundred:
a tall sliver standing between the square icons of Firefox and Steam. It was
inconsistent with itself as well. A game somebody had asked Steam for a shortcut
for wore a proper icon in that grid, because that entry is Steam's rather than
one of ours, so half the games wore icons and half wore covers.

They are two menus drawn to two rules, so they are now given two pictures. A
client draws every entry as a portrait card and keeps the covers; the grid gets
the icon Steam's own shortcut would have used.

**The address of that icon is in one file and nothing else in a seat has it.**
Steam keeps it in `appinfo.vdf` as `clienticon`, or as `linuxclienticon` for the
minority of titles that publish a Linux one: a hash under which the icon is
published as a Windows `.ico` of up to 256 pixels, or as a zip of PNGs. Nothing
in a manifest or on a store page carries it, and neither does the store service
that hands over a cover hidden behind a hash — what that answers with is a 32
pixel community icon and nothing larger.

So `polyseat-icons` reads that file. It is Valve's binary key-value format with
a table of key names in front of it, and the helper parses it far enough to find
two fields: a record says how long it is before it says anything else, so the
six hundred apps nobody asked about are stepped over rather than parsed. Before
any of that it looks in the seat's icon theme, where Steam leaves the icon of
every shortcut it has made. Same picture, no request, and it is what makes a
generated entry look like Steam's own.

**Nothing is worse off than it was.** With no network, or with this pass's
download budget spent, the 32 pixel icon Steam cached for its own library list
is used instead: a poor thing to draw at ninety six pixels, and still the game's
own icon rather than a picture of something else. A game with nothing anywhere
keeps its card, because an entry naming no icon at all is drawn as a blank
square. Lutris names its icons after the slug it knows a game by and those are
in the theme already; an AppImage arrives with its own, extracted from the file
by the scan that found it.

**Measured in a seat rather than reasoned about.** Against a real library all
ten titles resolved, eight of them at 256 pixels, one took the icon Steam had
already written into the theme, and a second pass made no request at all and
took 56 milliseconds. What nobody has done yet is look at the grid on a screen.

**Seats need provisioning again**, which the interface offers once the daemon is
updated: the helper is new inside a seat and nothing there has it until then.
Until that happens a seat goes on showing covers in its launcher, which is what
it showed before.

## 0.20.0

**A seat on a machine with two cards is given one of them.** Three things
inside a seat have to agree about which card, and until now only two of them
were told: the compositor through `WLR_RENDER_DRM_DEVICE` and Sunshine through
`adapter_name`, both pointed at the card `gpu_render_node` names or the one the
daemon found. The third is the game. The Incus `gpu` device passes every card
in the host through, so both render nodes were inside every seat, and a Vulkan
game takes whichever device its loader offers first. On the machine in issue #3,
an RX 9070 XT and a Radeon AI PRO R9700 with the second one named because it has
no display attached, that very likely means the game rendered on the card the
seat neither composites nor encodes on: every frame rendered on one card, copied
to the other to be composited and encoded, and one of that machine's two slots
runs at x4.

So the device names the card, and a seat with one render node in it has nothing
left inside it to get wrong. That is the answer rather than pointing the game at
a node with `DRI_PRIME` or `MESA_VK_DEVICE_SELECT`, because both of those are
read by the Mesa device select layer, which lives in a package no seat installs,
and neither of them says anything to a program that enumerates devices itself.

**Only where it can matter, and only while the machine still has that card.** A
machine with one card is left exactly as it was, and so is a seat whose chosen
card has been moved or removed. Incus does not ignore a PCI address that matches
nothing, it refuses to start the container:

```
Failed to start device "gpu": Invalid PCI address (no device found): 0000:09:00.0
```

measured against Incus 7.4, which is what would otherwise turn a card moved to
another slot into a seat that cannot be started at all. The device is written
again before every start, the way the management interface is, so a seat built
when this machine had a different set of cards is repaired by a restart rather
than by being built again, and that is also what takes the address back off.

**`gpu_all_cards` puts every card back in the seat.** For the machine that wants
that split on purpose: encoding on an integrated card to leave a discrete one
free for the game. It is an escape hatch rather than a feature, and the setting
says so: what it restores is the loader deciding which card the game takes,
because nothing here can decide it for them. Nobody has reported that setup, and
a report of it is worth more than the paragraph
[docs/installation.md](docs/installation.md) now carries about it.

```json
{ "gpu_all_cards": true }
```

**Seats are not touched by this.** The provisioning recipe is still generation
39, so an existing machine updates with a restart and no seat has to be
provisioned again. On a machine with two cards that restart is also what applies
the change.

**Unproven where it matters.** Both halves of this were measured here, on a
machine with one card: Incus accepts the address and hands the container
`card1` and `renderD128`, the host's own names, which is what keeps
`adapter_name` correct, and it refuses an address that matches nothing. The rest
is tested against sysfs trees built by hand, each check broken once to confirm
it fails. What nobody has run is a seat on a machine that really has two cards,
and that machine has not yet said which one its games were on.

## 0.19.0

**A seat this daemon cannot reach looks exactly like a seat that is not
running, and two machines reported it as one.** The pairing panel said "this
seat is not running" while the card beside it said Running. The cause is the
same on both: a seat takes its devices from the Incus default profile, and
Polyseat only owns that profile on a machine it initialised itself, because
`prepare.sh` skips `incus admin init --minimal` where a storage pool already
exists, which is the right thing to do to somebody else's Incus. Their profile
can hand a seat a macvlan or no interface at all, and both produce the same
seat: up, encoding, reachable from Moonlight and unreachable from the daemon
that built it. Issues #2 and #5, from two different machines.

So `eth0` is arranged rather than assumed. Where the expanded devices already
give the seat a port on a bridge or a managed bridge network, nothing is
written. Any other answer gets `eth0` attached to `incusbr0`, or to a bridge
this daemon makes when the host has none to offer. It runs while provisioning
and again before a start, so a seat built on such a host is repaired by a
restart rather than by being built again, and it is reported rather than fatal,
because a managed bridge needs dnsmasq and a build that dies is worse than a
seat that streams.

- **The pairing panel says which of the two it is.** "Not running" and "running
  with no address on eth0" were one message; they are two now, and the second
  prints the addresses the seat does have.
- **A failing address read is logged instead of swallowed**, and the wait
  before a seat is called ready waits for both interfaces and says what each
  one costs.
- **`prepare.sh` says what the default profile gives a seat as eth0**, which is
  the one line that would have answered both issues without a round trip.

**`sudo polyseat-lan-bridge` died on its last line and left two seats
stopped.** `${#STOPPED[@]:-0}` is the array length operator with a default
glued to it, which bash calls a bad substitution when it reaches the line and
not before. So the run did everything it promised, built the bridge, moved the
host address over, repointed both seats, and then died on its last step with
the two seats it had stopped left stopped and nothing said about them. The
array is initialised at the top of that section, so there was never anything
for a default to do. Issue #4.

The list of stopped seats is printed from an `EXIT` trap now as well, which
costs nothing on a run that reaches the end by itself. And the reason this is
not a one character commit is that nothing here could have caught it: `bash -n`
parses the broken line happily and shellcheck says nothing about it at any
severity, both measured rather than assumed, so neither CI step covering that
file had any runtime coverage of it. `host/test-lan-bridge.sh` lifts the three
functions out of the script by name and runs them against a recording stub for
`incus`, with no root, no network and no Incus. Against the broken line it
fails nine of its fifteen assertions.

**The report says what a running seat is encoding with.** The hardware template
asks for that line because it is the one that separates a card that works from
one that quietly fell back to the CPU, and such a seat starts, streams and
looks entirely healthy until somebody plays on it. It was also the only field
in that template asking for a value from the web interface rather than from a
command, and two reports in a row answered it with something else. A running
seat now carries it in `sudo polyseatd -report`:

```
  seat:                  lounge
    container:           Running
    interfaces:          eth0 10.233.136.54, eth1 10.20.30.94
    encoder:             nvenc (H.264, HEVC, AV1)
```

`libx264` there is said outright as the software encoder with the GPU path
broken, because anybody who can tell it from `vaapi` at a glance did not need
the report. It is the daemon's own read, so a report cannot describe a machine
differently from the way it is being run.

**One AMD machine has now run this.** [docs/amd.md](docs/amd.md) opened with
"Nobody has run this on an AMD card" from the day it was written and no longer
does. Issue #3 is a CachyOS host with an RX 9070 XT and a Radeon AI PRO R9700
in it, `gpu_render_node` naming the second because it has no display attached,
and a seat that was built, came up and streamed. Three things that could only
ever be answered by a card are answered: the detection and the override are
right on a real AMD machine, the package set installs on one, and wlroots does
render headless on `amdgpu` inside a container. What it does not settle is
whether it encodes in hardware, which is what the encoder line above exists to
say.

And it turned up something that document had no line for. On a machine with two
cards, three things have to agree about which one, and this sets two: the
compositor through `WLR_RENDER_DRM_DEVICE` and Sunshine through `adapter_name`.
The game is the third and nothing points it anywhere, because the Incus `gpu`
device passes every card in the host through and a Vulkan game takes the first
device the loader offers. Where that is not the card the seat composites and
encodes on, every frame crosses the bus twice. Nothing changes about it here.
It is written down, and the machine that has two cards has been asked what its
games are really running on.

**Seats are not touched by this.** Nothing here changes how one is built, the
provisioning recipe is still generation 39, so an existing machine updates with
a restart and no seat has to be provisioned again. A seat whose `eth0` came
from somebody else's default profile is repaired by that same restart.

## 0.18.1

**A seat with the CUDA toolkit in it could not be provisioned any more.** The
run ended in the package step with `error: failed to commit transaction
(conflicting files)` and `opencl-nvidia: /usr/lib/libnvidia-opencl.so.1 exists
in filesystem`. On NVIDIA the driver is injected by `nvidia.runtime` rather than
installed, which is why every pacman call in such a seat carries
`--assume-installed` for the virtual driver packages. `opencl-nvidia` is not one
of them: `cuda` names it as a hard dependency, so assuming `opencl-driver` does
nothing for it, and the package ships the same `libnvidia-opencl.so` the
injection has already written. It is the fifth flag now, and it sits in
`driverFlags` where the other four are, rather than on one step.

**The seats this bites are the ones the HDR spike touched.** That spike built
Sunshine from source and left `cuda` explicitly installed, 4.7 GiB of it, in
whichever seat it ran in. Installing kept working, because `cuda` was already
satisfied and never entered a transaction; the next plain `-Syu` that had an
upgrade for it did not. The spike's own script passed the flag and called it
specific to its step, which is exactly what it is not: once the toolkit is in a
seat, every later pacman call in that seat needs it. A seat that never saw the
spike, or an AMD seat, was never affected.

**Nothing needs the toolkit, so it can also just go.** Sunshine comes from the
pinned upstream release and links no CUDA at all; `pacman -Rs cuda` takes `cccl`
with it and gives back the 4.7 GiB. The flag stays regardless, because the next
seat that acquires `cuda` for some other reason should not repeat this.

**Proven on hardware on 2026-09-19**, on the seat that hit it: the provisioning
run went through with the flag in place, `cuda` upgraded from 13.3.1 to 13.4.1,
and `opencl-nvidia` stayed uninstalled. No seat needs building again for this
release.

## 0.18.0

**The desktop's launcher is a grid of icons now, and it can be used without
aiming.** fuzzel's list of narrow rows is replaced by nwg-drawer, full screen,
with large icons and the same entries: the installed games with their covers,
Steam, Firefox, the flatpaks. On a controller the D-pad steps from icon to icon,
Y or Start opens one and B closes it; the focused icon is drawn in the bar's
blue so it can be followed through a stream. Pointing at an icon and pressing X
pins it to a row at the top. The bar stays visible and usable above it, and the
grid doubles its icons and its text on a client above 1800 pixels tall, so a 4K
television is not a strip of stamps across a room. This needs the seats built
again, because the package is new.

**The D-pad never did anything, and now it is arrow keys.** The pointer helper
listened for `BTN_DPAD_*`, and every pad Sunshine gives a seat, Xbox,
PlayStation or Nintendo, reports its D-pad as the axes `ABS_HAT0X` and
`ABS_HAT0Y`. Read in inputtino's source. The help text in the first terminal
had promised arrow keys all along.

**Games from the launcher start through `polyseat-capped`.** A game entry used
to put the framerate cap in its `Exec` line as `env ... LD_PRELOAD=/usr/$LIB/...`.
nwg-drawer starts entries through `env -S`, which refuses a bare `$LIB` with
exit 125, so every game in the new grid would have failed to start. The entry
now names a small script that sets the same two variables and replaces itself
with the game; a test starts an entry exactly the way the drawer does and checks
the variables arrive. The daemon places the script before it writes the first
entry that names it, so a seat that has not been built again yet keeps starting
its games from fuzzel in the meantime.

**Every seat carries GE-Proton now as well, and still runs everything under
Proton CachyOS.** The default is unchanged and deliberate: Proton CachyOS is
what a seat streams under, because its releases are about latency and a stream
has none to spare. GE is the other kind of build - its release notes are named
games and named launchers, window modes, logins, controller mappings - so it is
what somebody reaches for when one game misbehaves. Having it there changes
nothing by itself; Steam picks it per game under Properties, Compatibility.
Having it missing means finding out on the evening a game needs it and then
waiting for a download, which is why it is installed rather than offered.

Seats that already exist pick it up without being provisioned, on the same six
hourly pass that updates the other tool, because the setting is stored as a
refusal rather than as a wish. A seat short of disk can still say no on its card
under Edit, which removes it and says so, since a game that was set to use it
falls back to Valve's Proton.

It arrives the way Proton CachyOS does, from the project's own release with its
published checksum, fetched and unpacked by the seat, and it is updated on the
same six hourly pass. Adding it was mostly a matter of writing down what the two
have in common: a name on disk, a label, the compression upstream chose and how
a tag becomes a menu name. Both keep a fixed identity across updates, so Steam's
per game settings survive - which matters more for GE, since it publishes
weekly. The cost is 1.6 GB per seat unpacked, measured in a seat, which is why
it is a choice rather than a default. Installing it into a running seat takes
about half a minute and runs as a job, so the save returns at once.

**The pinned Sunshine is 2026.914.233613, which closes a high severity hole in
the one before it.** [GHSA-fp6g-27w5-489j](https://github.com/LizardByte/Sunshine/security/advisories/GHSA-fp6g-27w5-489j)
is Linux only and every release from v0.19.0 to 2026.906.222525 has it: the
package gives the binary `cap_sys_admin` and `cap_sys_nice` as file
capabilities, and the Qt tray initialised GUI libraries while honouring the
module loader variables in its environment, so whoever controls that environment
could have native code loaded with those capabilities. `getcap /usr/bin/sunshine`
in a seat here answers `cap_sys_admin,cap_sys_nice=p`, so this is not
theoretical. In a seat the environment belongs to the player, since Sunshine is
that user's own unit, so the party this lets over the line is the party the seat
exists to keep on this side of it. What bounds it is that the container is
unprivileged: those capabilities are the seat's own, and container root is host
uid 1000000. **Seats have to be built again for this**, which the interface
offers.

**Pairing a device gets its own patience, because that release made it wait.**
`POST /api/pin` is the same path with the same body, but Sunshine now holds the
connection until Moonlight has finished the handshake or `ping_timeout` has
passed, and answers whether the device is paired rather than whether the PIN was
taken. That default is ten seconds, which was also the limit this daemon put on
every call to a seat, so a correct PIN could arrive as "reach Sunshine in the
seat: context deadline exceeded" while the device paired perfectly well. Pairing
now gets forty-five seconds and everything else keeps its ten, and the message
for a refusal says what a refusal now covers. Nothing else Polyseat says to
Sunshine moved: the other three routes are byte-identical handlers at the same
paths, the CSRF gate still passes a request carrying neither Origin nor Referer,
no configuration key was renamed, the prep command environment is unchanged and
the package pulls in nothing new.

**Pairing and streaming were both run against a seat on this build** on
2026-09-16: a client paired through the interface without the timeout this
release had to be adjusted for, and streamed from seat vince afterwards. That
covers the changed capture path as well - the one this could not have answered
from the source, since the seat's output has no monitor behind it and now takes
the plain allocation path.

**Two things underneath that release are worth knowing about before they
surprise somebody.** libvirtualhid splits the virtual mouse in two, so a
streaming seat has `libvirtualhid Mouse` and `libvirtualhid Mouse (Absolute)`
where it had one, and a corrected initialiser turns `native_pen_touch` on by
default on Linux as well. The second mouse was checked on the host rather than
reasoned about: it comes up `0600 root:root` with `LIBINPUT_IGNORE_DEVICE=1` and
no `uaccess` tag, like the other four, because the udev rule matches
`libvirtualhid*` by glob. Nothing had to change for it.

**Seen in a seat, not yet through a client.** Seat vince was built on this on
2026-09-16 and the grid was opened, photographed and driven there: a virtual pad
feeding `ABS_HAT0Y` moved the focus into the grid icon by icon, the focused icon
is legible at a glance, and the Y button started the entry under it and closed
the grid behind it. The sizes were measured at 1920x1080 and at 3840x2160. What
that run cannot say is how it feels over a real stream, so the open question is
now Moonlight on a television and on a phone, with a real controller.

Three things were found by doing it, and all three were things the tests could
not have said: GTK ignores `GDK_SCALE` on Wayland, the launcher had no
`SWAYSOCK` to ask sway anything with, and a font size in pixels does not scale.

## 0.17.0

**No new seat could be built, because the pinned Sunshine no longer existed.**
0.16.0 pinned 2026.904.234309, a pre-release that had been run on a seat here.
LizardByte deleted it from the release list when the stable two days later
shipped. `sunshinePackage` resolves the pin by tag, so from that moment every
provisioning run ended at the Sunshine step with `the Sunshine release could not
be looked up: 404 Not Found`. Seats already carrying that build were untouched:
the step returns early when pacman reports the pin installed. The lesson is
narrower than "do not pin" and is written above the constant - a pre-release can
be withdrawn under the pin, and a stable stays.

**The pin is 2026.906.222525, and it closes five advisories the old pin was
open to.** Two need nothing but reaching the seat's network:
[GHSA-36ff-frg7-492f](https://github.com/LizardByte/Sunshine/security/advisories/GHSA-36ff-frg7-492f),
where a pairing PIN could be applied to a session the operator did not mean to
approve, and
[GHSA-c428-87f8-rrv5](https://github.com/LizardByte/Sunshine/security/advisories/GHSA-c428-87f8-rrv5),
an unauthenticated crash from a short ENet packet. The other three need a paired
client. A seat's Sunshine listens on the LAN bridge by design, so these are
reachable from where the clients are. **This one is a stable release**, so
"update software" no longer installs a pre-release.

**What Polyseat says to Sunshine was checked against the source at that tag
rather than assumed.** `/api/pin`, `/api/clients/list`, `/api/clients/unpair`
and `/api/apps` are all still routed; `POST /api/pin` still takes
`{pairing_id, pin, name}` and `GET` still answers
`{pairings:[{id, name, address}]}`, which is what `internal/sunshine` already
speaks. The CSRF gate lets a request through untokened when it carries neither
`Origin` nor `Referer`, which is what a Go client sends. Neither config key this
release renamed - `output_name` and `ds5_inputtino_randomize_mac` - appears in
the seat's `sunshine.conf`. libvirtualhid was already the input backend the
previous pin carried, and the udev rule and the broker were fixed for it in
0.16.0. **The streaming half is still owed on hardware:** pair a client against
a seat built on this and watch that input stops at the seat boundary.

**A seat says who is streaming from it by name now, not only by address.**
Sunshine puts the paired name of the client it verified into the environment of
the prep commands as `SUNSHINE_CLIENT_NAME`, which is exactly the thing
`polyseat-session` carried a comment regretting it could not have. The address
stays beside it and is not merely a fallback for seats on an older build: it
answers which machine rather than which pairing, and a name is chosen by whoever
set the client up, so two of them can be the same. Seats whose Sunshine predates
the pin leave the field out and read as they did before.

**The seat grows by a tray it has nowhere to draw.** Sunshine's system tray
moved to Qt, so its Arch package now depends on `qt6-base`, `qt6-svg` and
`gtk3`. The package step runs `pacman -Syu` immediately before the Sunshine
step, so they resolve without anything further.

## 0.16.0

**A seat's PS5 controller was readable on the host desktop, and the check meant
to stop that had never run in a packaged install.** `/dev/input/js2` carried an
access control entry for the desktop user, and `js` is how Steam finds a
controller. The udev rule calls a helper by absolute path to ask which container
created a device; it named `/usr/local/lib/polyseat/device_owner.py`, which is
where `host/install.sh` puts the helpers when Polyseat is built from a checkout.
The package puts them in `/usr/lib/polyseat` and ships the same rule file. So
the program behind that `IMPORT` did not exist, udev set nothing, and the
structural gate could not fire once. Both directories are named now, `/usr/local`
first and `/usr` second, the order the daemon already uses to find its own
commands.

**It went unnoticed because the name patterns underneath were carrying it
alone.** Everything a seat created was also called `*passthrough*` or
`Sunshine*`, so the belt was missing and the braces held. Sunshine then began
emulating a DualSense and naming it `Wireless Controller`, which is exactly what
a real DualSense is called - that name cannot go on the list without hiding the
controller somebody plugs into the host from the host - and with the structural
half dead there was nothing left. The answer had been there the whole time: the
uhid observer had already written `{"0005:054C:0CE6.002A": "joser"}`.

**`check-hardening.sh` now reports whether the helper the installed rule names
actually exists.** A missing `IMPORT` program is not an error udev tells anybody
about, which is how this survived several releases. It also says, when it finds
an open device, that reloading the rule will not close it: a reload and a
trigger left the leaking pad exactly as it was, and only unplugging it helped.

**Sunshine is pinned, and no longer updated to whatever is newest.** Every seat
used to take GitHub's latest release, resolved at provisioning time and again
whenever somebody pressed "update software". Two changes now on Sunshine's
master break a seat: one answers 400 to the pairing call Polyseat has made for
fifteen releases, the other is the rename above. Both would have arrived in
every seat at once, on the first update after the release carrying them, at a
moment nobody chose. `SunshinePin` is a constant in `internal/seat`, and moving
it means installing that version into one seat, pairing a client against it,
watching where the input goes, and only then changing the number.

**The pin is 2026.904.234309, which is a pre-release, and that was done in that
order.** Stable is four months old and has neither change; the pre-releases in
between carry every one worth having. Whether a version is a release or a
pre-release decides nothing here - what makes it safe to pin is that somebody
ran it. Following the pre-releases as a channel would be the old behaviour at a
higher frequency; pinning to one that has been tested is not. **A seat's
"update software" therefore now installs a pre-release**, and seats already
built stay where they are until somebody presses it.

**"Behind" means behind the pin.** It used to mean behind upstream, so the
interface said a newer Sunshine existed while the button beside it meant "take
it, untested". What LizardByte have published is still looked up and has a line
of its own, without a flag, naming both versions and calling neither one newer:
the pin sits ahead of stable today and will sit behind it again.

**Pairing works against both Sunshine builds, and says who is waiting.** The new
route needs a `pairing_id` and refuses a body without one, so both shapes are
spoken; telling the builds apart turns on a field being absent rather than empty,
because an older Sunshine says nothing about what is waiting and a newer one with
nobody waiting says so with an empty list. The panel now names the waiting device
and its address, fills in the name field while it is empty, says nobody is
waiting before a PIN is typed rather than after, and refuses to guess between
several - a wrong PIN cancels the request it was aimed at. A seat whose Sunshine
predates the route draws none of this rather than claiming nobody is waiting.

**The device list stopped needing a page reload**, which is older than all of
this. `POST /api/pin` hands over the PIN and answers immediately while the
pairing itself is a handshake that runs afterwards over the streaming port, so
asking for the list the instant the POST returned got the list from before.

**The input broker checks a seat tag where a name carries one instead of
requiring one**, and the tag matters less than it looked. A uinput device is
traced to the cgroup of the process holding the descriptor that made it, so
keyboards and mice are attributed structurally and the rename changes nothing
for them. Gamepads are the exception, and there the old rule refused a device
whose descriptor pointed at this very seat because the name did not also say so:
silence treated as disagreement. A name contradicts now only when it carries the
name of another seat that exists, which the daemon passes in - `(libvirtualhid)`
is a library, `(virtual)` and `(absolute)` are shapes, and a rule counting any
bracketed word refused a seat its own pad.

**The broker has tests, the first it has ever had, and CI runs them.** It runs as
root on a host with real seats, which is why nothing could go near it before;
the two functions that decide which devices enter a seat need no root, no seats
and no devices. That is the decision here that can be wrong quietly: a device
that does not arrive is a complaint within the minute, and a device that arrives
in the wrong seat is somebody else's mouse on your screen.

**HDR is not in this release and there is now a recipe for it.**
`spike/m8-hdr` gets HDR out of a seat with no monitor behind it, with Moonlight
reporting Rec. 2020 and SMPTE 2084 PQ at 10 bits and the picture confirmed by
eye. It needs a patch to wlroots and one to Sunshine, both submitted upstream
and neither merged, so no seat provisioned by this release does anything new.

**No seat has to be built again**, but two things have to be put in place by
hand after updating. The udev rule is replaced by `install.sh` or the package,
and a device that is already open stays open: unplug a controller or restart a
seat's session so it is created again. And a seat only reaches the pinned
Sunshine when somebody presses "update software".

**What is proven and what is not.** Everything above was measured on this host
rather than reasoned about, which is why the release took a day longer than it
was going to. Pairing was run against a live build carrying the new route. Both
seats were put on that build with a controller each: nine devices and seven, no
overlap, every node and both hidraw nodes `root:root 0600` with no ACL, and both
pads attributed through the observer rather than by name. `POLYSEAT_OWNER=container`
appears on the pad that leaked. What is not proven is the uhid name fallback in
anger - both controllers took the structural path, so the rule corrected here
was not the one deciding - and the `.deb` and `.rpm`, which are where they have
been since 0.9.0: built, reasoned about, never installed.

## 0.15.0

**A virtual machine could stop every seat on the host from starting, and what
said so blamed the VPN.** After a reboot both seats failed with the line 0.13.2
was written for

    Failed to run: /usr/lib/incus/incusd forklxc joser ... exit status 1

and the repair that release added did not run. It clears the `net_cls`
hierarchy `mullvad-daemon` mounts only when nothing is in it, and this time
something was: one process, which the message then called "almost certainly
mullvad-daemon". It was `qemu-system-x86_64`. libvirt puts every virtual machine
it starts into each cgroup v1 controller it finds mounted, and systemd does the
same for its scopes, so a Windows VM had been sitting in Mullvad's hierarchy
since boot without anybody having put it there. Two daemons that know nothing
about each other, and between them a host that could not start a seat until one
of them was shut down.

**What a hierarchy is for now decides who counts as using it.** `net_cls` does
one thing: it writes a class id onto the packets of the processes in a cgroup,
for something further down the stack to match on. A cgroup whose
`net_cls.classid` is zero has no id to write, so nothing about its processes'
traffic depends on the hierarchy being mounted, and unmounting it takes nothing
away from them. Mullvad's own cgroup carries a real class id — 5087041 on the
machine this was found on — and a process in that one is an application
deliberately kept outside the tunnel. That is the case the restraint was written
for, it is the case it still refuses to touch, and it is now the only one. A
hierarchy for some other controller, where there is no class id to read the
question off, is counted as before.

**A hierarchy that is left alone now names what is holding it.** The message
used to say "with 1 process in it" and then point at `mullvad-daemon`, which is
right about the mount and was wrong about the process. It now carries the cgroup
and the name of what is in it — `with 1 process in mullvad-exclusions (firefox)`
— because somebody deciding by hand whether unmounting is safe needs to know
which of the two daemons they are looking at, and one number told them the
wrong one.

**No seat has to be built again.** This is `internal/hostcg` and nothing else.

**What is proven and what is not.** On this host, with the VM running and its
cgroup in `net_cls`, both seats started at 18:12 on 2026-09-03 and the mount was
gone from `/proc/self/mountinfo` afterwards while `mullvad-daemon` had been
running untouched since 17:04. Shutting the VM down after that unmount, which
leaves libvirt tearing down a cgroup under a mount point that is no longer
there, produced a clean `Deactivated successfully` and nothing else — the one
cost of clearing a hierarchy somebody's virtual machine is in, paid and
measured. What is not proven is the other half: `mullvad-exclusions` was empty
here, so the refusal path was measured against a fixture rather than an
application really kept outside the tunnel. The `.deb` and the `.rpm` are where
they have been since 0.9.0: built, reasoned about, never installed.

## 0.14.1

**The package wrote into a directory belonging to another package and did not
say so.** 0.14.0 installs the launcher icon into
`/usr/share/icons/hicolor/scalable/apps`, and that hierarchy belongs to
`hicolor-icon-theme`. `namcap` reported it as an error rather than as one of the
six warnings `packaging/README.md` calls expected, which is the difference that
list exists to make visible.

**All three packages now name it.** It is a few kilobytes, it pulls in nothing,
and every desktop has it already. What it covers is the host that does not: the
directories the package made would have belonged to nobody, and without the
theme's `index.theme` there is nothing for the icon to be found through.

**No seat has to be built again**, and the daemon is untouched. This is one line
in `packaging/aur/PKGBUILD` and one in `packaging/nfpm.yaml`.

**What is proven and what is not.** namcap found this in the build of 0.14.0 and
the fix is the dependency it named; whether its output is back to the six known
warnings is what this release's build says rather than something claimed here.
The `.deb` and the `.rpm` are in the position they have been in since 0.9.0:
built, reasoned about, and never installed on a Debian or a Fedora machine.

## 0.14.0

**Getting to the interface began with remembering a port number.** Polyseat is a
web page, and the machine it runs on had nothing on its own desktop that pointed
at it: no entry in the menu, no icon, nothing to click. Whoever sat down at the
host typed an address they had to know already, or went looking for the line the
installer printed on the day it was installed.

**There is now a Polyseat entry in the application menu**, placed by
`host/install.sh` into `/usr/local/share` and by all three packages into
`/usr/share`. It opens `https://localhost:47800`, which is the host talking to
itself.

**No seat has to be built again.** This is two files and where they are put.

- **localhost, and not the address the installer prints.** That one is this
  machine's address on the network, meant for the phone or the laptop the seats
  are managed from. This file is only ever read on the host itself, and the
  default listens on every interface, so the loopback is one of them.

- **The port is written out a third time**, because a `.desktop` file cannot
  read a config. `install.sh` and `polyseat.install` already carry a copy for
  the same reason. A host that has moved `listen` elsewhere edits the `Exec`
  line.

- **`Exec=xdg-open` rather than `Type=Link`.** A link entry is how a file
  manager writes down a URL, and it is not shown in an application menu, which
  is the whole point of the file.

- **One main category and not two.** Game and System both fit something that
  manages gaming seats, and a menu given both is entitled to show the entry
  twice; `desktop-file-validate` says so. Game is the one somebody looking for
  this would open, which is what decides it.

- **The icon was drawn at 22 pixels and checked at 128.** A screen that is
  switched on, divided into four seats with one of them taken, in the blue and
  the amber `internal/web/style.css` already uses, so the icon and the page it
  opens agree. A bezel outline and a monitor stand were both in an earlier draft
  and both closed up into a smear at panel size.

- **The icon is placed before the entry, and that order is a fix rather than
  tidiness.** A running desktop reads a new entry the moment it appears, and one
  that names an icon which is not on disk yet is remembered without a picture.
  On Plasma it stays that way until the shell is restarted, long after the file
  has arrived. Found the way these things are found: on the desktop this was
  written on, with the two files half a second apart.

- **There is no tray icon**, which is where this started. It would want a second
  binary with a GUI toolkit and C libraries, in a project whose package has
  three dependencies and is meant to run on a host with no desktop at all; a
  tray that Plasma has, GNOME needs an extension for and sway does not have; and
  a polkit rule so that a user session may restart a system service, which is a
  security decision rather than a convenience. The interface already has a
  restart button, and it is reachable from the entry this release adds.

- **CI reads both files with the tools a desktop uses.**
  `desktop-file-validate` on the entry, and librsvg rendering the icon at 22 and
  128 pixels. Neither kind of mistake fails a build, a test or `go vet`: they
  fail as an entry that is not in the menu, or is in it without a picture, on a
  machine nobody here is sitting at.

**What is proven and what is not.** Both files were installed on the Plasma 6
Wayland desktop this was written on, and the entry is in the menu with its icon.
`host/test-install.sh` and `host/test-package.sh` gained three assertions
between them and neither has been run against a virtual machine since. The
`.deb` and the `.rpm` are in the position they have been in since 0.9.0: built,
reasoned about, and never installed on a Debian or a Fedora machine.

## 0.13.3

**The screen that says Polyseat is restarting ended before the restart did.**
It covered the page, counted the seconds, and after eight of them reloaded
whether or not anything had happened. Often enough the daemon was still on its
way out at that point, so the page reloaded into the old process and that
process then died underneath a page that had just been told everything was
fine: cards that were true a moment ago, an event stream that dropped again,
and no sign left that a restart had been asked for.

Eight seconds was a guess about a stop that has no fixed length. The unit
allows thirty seconds for it and this daemon can use twenty-five of them
waiting for the seat manager to let go, the transient unit that does the
restarting fires a second out and then queues like any other systemd job, and
a machine with something heavy running is slower than all of that.

**The daemon now says which daemon it is, and the page waits for that to
change.** Every process names itself once at startup, gives the name out on
`/api/session` and puts it in the answer that agrees to a restart, so the page
holds the name of the process that agreed to go. Whatever answers afterwards, a
different name is a different process and the restart is over. Nothing is read
off a clock.

**No seat has to be built again.** This is the daemon and the page it serves.

- **The name is eight random bytes and not the startup time.** The startup time
  would have done the same job while telling anybody who reached the port how
  long the machine had been up, and the endpoint that carries the name answers
  before there is a session: the page has to know which of the two interfaces
  to draw before it can ask for anything else.

- **Having seen the daemon go and answer again still counts, but no longer on
  its own.** It is what decides a restart into a build old enough to have no
  name, and there it is the only thing there is. Where there are two names to
  compare, they decide it: a dropped connection is a daemon that is stopping,
  but it is also a laptop's radio, and a process that gives its old name back
  afterwards is the old process either way. Before this, any blip followed by
  any answer was read as a finished restart.

- **Two minutes without an end now says which of the two failures it was.** A
  daemon that answered the whole time is not one that failed to come back, it
  is one that never left, and what did not happen is the transient unit. That
  unit is started with `--collect`, so it is gone by the time anybody looks;
  the page names `journalctl -u polyseat-restart` rather than a status that
  would report nothing.

## 0.13.2

**A seat that had been stopped would not start again, and what said so named
nothing to do with the reason.** The interface showed

    Failed to run: /usr/lib/incus/incusd forklxc joser ... exit status 1

which is a helper and an exit code. The reason was in
`/var/log/incus/<seat>/lxc.log`, a file only root can read: `Unsupported cgroup
layout (hybrid)`. LXC 7 refuses to start any container on a host it calls
hybrid, and one cgroup v1 mount anywhere under `/sys/fs/cgroup` earns that name
even when everything else on the machine is unified.

The mount was nothing the machine's owner had done. `mullvad-daemon` mounts
`net_cls` for its split tunneling every time it starts, has no option to leave
it alone, and puts it back after every reboot and every update. Seats that were
already running when it appeared kept running, so what it looked like was one
broken seat rather than a host that could no longer start any. An afternoon went
into the seat, its devices and the Incus version before the layout was even
suspected, which is the failure this release is really about: not the mount, but
that nothing on the way from the button to the log mentioned cgroups.

**The daemon now clears such a hierarchy out of the way itself, and only when
nothing is in it.** An empty hierarchy is evidence that nobody uses the feature
it belongs to, and clearing it costs its owner nothing they would notice. One
with processes in it belongs to somebody who is relying on it, and that one is
left alone and explained instead, with the command that would clear it and what
clearing it would cost. Split tunneling stops working until `mullvad-daemon` is
next started, and the mount comes back when it is.

**No seat has to be built again.** This is in the daemon alone.

- **The check happens after a start has failed, not before one is attempted.**
  Refusing a start because the layout looks wrong would be a claim that it
  cannot work, and that claim is only as good as one reading of a version of LXC
  that has changed before. Get it wrong and a machine that would have run seats
  is told it cannot, with no way for the person in front of it to disagree.
  Asked only after a real failure, it cannot be wrong in that direction: on a
  host where everything works, none of this ever runs.

- **What it looks at, though, is read before the start rather than after it.** A
  failing start destroys the evidence it would be judged on. LXC makes cgroups
  of its own in every hierarchy on the host and moves the attempt's processes
  through them, so a host asked afterwards reports processes that belong to the
  failure itself, and the failure ends up vouching for its own irreparability.
  On hardware it reported two processes, none a second later, in a cgroup that
  no exclusion list would have been written for in advance.

- **Counting who uses a hierarchy counts the child cgroups and never the root.**
  In cgroup v1 every process on the machine is a member of the root of every
  mounted hierarchy, so a host with nothing in `net_cls` still shows several
  hundred there. Counting those would call an untouched hierarchy busy and turn
  the one case that can be fixed into the one case that is refused.

- **Whether the mount is gone is decided by the mount table, not by what
  `umount` printed.** A failed start can remove the mount by itself: it is a
  shared mount, and an unmount inside the namespace LXC builds propagates back
  to the host. `umount` then says "not mounted" and exits 32, which is the
  wanted state arriving by another route. An earlier version of this read that
  as a failure and skipped the retry while standing in front of the result it
  had asked for.

- **`polyseat-report` gains a `cgroup layout` line.** It sits with the kernel
  and the CPU in the Machine section, because it is exactly the kind of fact a
  report exists to carry and no amount of reading a seat's own state would have
  produced it.

## 0.13.1

**The whole machine stuttered for about a second, every 70 seconds, whenever
seats were running.** Reported from the host's desktop and confirmed inside a
seat's game, so it was not a desktop problem: everything drawing on that machine
stopped at the same moment. Found by measurement rather than by reading code,
and what the measurements ruled out matters as much as what they found. No gap
in the scheduling, none in the input path, no error and no throttling from the
card, and the driver answering a query every 250ms straight through it.

What lined up was the period. Six stutters came 70, 71, 69, 71 and 71 seconds
apart, and a watch on every process start found four things on exactly that
clock in one seat: `lutris`, `Xwayland`, `glxinfo` and `vulkaninfo`. Running the
listing command by hand reproduced the stutter on demand.

**Big Picture still came back windowed after a game**, because the fix in 0.13.0
matched an English window title and Steam translates it. A German session calls
the window "Big-Picture-Modus", so the watcher, the sway rule and the launcher
all matched a window nobody had.

**Seats have to be built again.** The recipe is at generation 37, which is what
puts the new watcher and the corrected rule into a seat. A few minutes per seat.
The stutter is fixed in the daemon alone and needs no rebuild.

- **The game listing is kept until Lutris changes on disk.** Asking Lutris what
  it has means starting Lutris, and it is a GTK application: it brings up
  Xwayland and probes the card with glxinfo and vulkaninfo. Three fresh GPU
  contexts once a minute, on a card shared by the host's compositor and every
  seat's. A stat of its database now answers whether anything changed, without
  starting anything.

- **A seat with no Lutris costs a stat.** It used to cost a failed exec a
  minute, and a Lutris that has never been run answered with nothing at all,
  which read as "could not be asked" and had it asked again a minute later.

- **The listing is only remembered when it was really taken**, so one failed
  read does not freeze Moonlight's list until somebody installs a game.

- **Big Picture is found by what happened, not by what it is called.** The
  watcher follows sway's own events: a window loses fullscreen, another takes it
  in the same moment, and when that one closes the first gets it back. That is
  language independent and application independent, and it leaves $mod+f alone,
  because leaving fullscreen by hand is the same first event with nothing after
  it. The whole recorded session from the seat runs as a test.

- **The title match that remains is a pattern the three files share**, and a
  test holds them to it. The cold start branch also fires only the first time it
  sees a window, so a rename by Steam no longer drags a player back into Big
  Picture after they left it.

- **The input broker reads an extended attribute instead of starting getfacl.**
  Two seats meant 23 getfacl processes a second, forever, to ask whether a
  device node still carries an access list naming somebody. Measured at 885us a
  call against 0.7us for the read. It also fixes what that call had wrong: it
  looked only at named users, and an entry naming a group opens a node exactly
  as far.

## 0.13.0

**A seat's software came from three places and the update knew about two of
them.** pacman does not know a flatpak exists, nothing in the daemon ever ran
`flatpak update`, and no timer inside a seat does either, so a seat could report
itself up to date with every application the player installed months old. Found
by reviewing the update path rather than reported.

**And Big Picture came back windowed after every game.** Reported from a couch,
with a photograph: quit a game and Steam Big Picture is an ordinary tiled window
next to the welcome terminal. Not a Steam problem, and not the title race the
existing helper was written for.

**Seats have to be built again.** The recipe is at generation 36, so every seat
is marked stale and wants provisioning. That is what puts the new helper in it
and adds the line that starts it. A few minutes per seat, and the flatpak half
of this needs no rebuild at all.

- **The check asks Flathub what is waiting, and the update installs it.** As the
  player, because a flatpak installed with `--user` lives in their home and
  root's installation in a seat is empty. The card counts it separately,
  "3 packages, 1 flatpak", because the two are updated by different things.

- **Applications only, not runtimes.** A runtime update is fetched by the update
  either way, and a count of three that means Discord and two things called
  `org.freedesktop.Platform` is not one anybody can act on.

- **A flatpak failure does not fail the update.** By the time it runs, the
  packages and Sunshine are installed. A Flathub outage marking the seat as
  failed would also skip the session restart that makes the rest of it take
  effect, so it is a line in the seat's log and a count that stays where it was,
  which is the seat saying it is still behind, which it is.

- **sway allows one fullscreen container per workspace.** So a game going
  fullscreen is sway taking fullscreen away from Big Picture, and nothing gave
  it back: the rule in the configuration fires when a window is mapped, and that
  window was mapped long before. `polyseat-bigpicture` stops insisting once it
  has seen fullscreen, deliberately, so that leaving Big Picture for the desktop
  does not drag you back into it.

- **`polyseat-bigpicture-watch` watches instead of polling.** It reacts to a
  fullscreen window closing, which is a game ending, and to a window becoming
  Big Picture by being mapped or renamed as it, which is the cold Steam case the
  title rule cannot catch. It ignores `fullscreen_mode` changing on a window
  that stays, because that is `$mod+f` and undoing it would mean killing the
  helper to use the seat.

- **The Sunshine lookup can no longer spend a seat's whole turn.** Both halves
  of a look ran on one context, so a request to GitHub that hangs rather than
  refuses left nothing for the seat, and the card reported "the seat could not be
  asked" about a seat nobody had asked. Twenty seconds for the lookup now,
  inside whatever the caller allowed.

## 0.12.2

**0.12.1 stopped the update check from working at all, and this puts it back.**
The directory it started making for each run is one only its owner may enter,
and pacman has not downloaded as its owner since 6.1. Anybody who installed
0.12.1 sees every seat report a failed sync; this is the fix and there is
nothing else in it.

**Seats are not touched by this.** Nothing here changes how one is built, so an
existing machine updates with a restart and no seat has to be provisioned again.

- **`mktemp -d` makes a directory at 0755 now.** It makes one at 0700, and the
  download runs as `alpm` in a sandbox because Arch ships `DownloadUser` set, so
  the sync stopped before a byte was fetched:

  ```
  error: could not open file .../sync/download-XXXX/core.db.part: Permission denied
  error: failed to setup a download payload for core.db
  ```

  0755 is what pacman's own `/var/lib/pacman/sync` has, for the same reason.
  Measured in a seat with the two modes run side by side, 0700 exit 1 and 0755
  exit 0. The test asks the same question the download user was asking, and
  fails against 0.12.1 with `mode is 700`.

- **The card reports the line that names the file.** A failed sync ends with
  "failed to synchronize all databases (failed to retrieve some files)", which
  is the last line and the least useful one: no database, no mirror, no reason.
  0.12.1 put exactly that on the card. The lines above it carry all three, and
  the first of them is what is shown now.

## 0.12.1

**Both seats said the package mirrors could not be reached, and they were
reachable.** Reported against 0.12.0 from a running machine, with the same sync
answering in two seconds when it was run inside the seat by hand. Pressing Check
for updates took a very long time to arrive at the same sentence. Nothing about
the network was wrong.

**Seats are not touched by this.** Nothing here changes how one is built, so an
existing machine updates with a restart and no seat has to be provisioned again.

- **The check ran in one fixed directory whose first act is `rm -rf`.** Two
  callers start it and neither knows about the other: the six hour pass, and the
  button. The pass does not mark a seat busy and the button only refuses a seat
  that is busy, so both can run in one seat at once, and the second one deletes
  the sync database the first is in the middle of writing. pacman stops on a
  file that vanished under it, and what the seat reports is a failure of the
  network. It is also the one shape of this nobody can reproduce afterwards: a
  command somebody runs themselves collides with nothing. Every run gets a
  directory of its own from `mktemp -d` now, and takes it away again.

- **Whatever pacman said went to `/dev/null`,** and every non-zero exit became
  the same sentence about mirrors. A name that will not resolve, a signature
  that will not check, a full disk and a database deleted underneath all arrived
  as one guess, which read as a measurement and was not one. The last line of
  what pacman said is what the card shows now. The old sentence is kept for the
  case it was always right about: pacman failing with nothing to say.

- **The wait is bounded at 45 seconds.** pacman works through the mirrorlist
  with a timeout per connection and no bound of its own, and the button holds
  the request open for all of it, so a seat whose sync fails slowly looked like
  a button that had hung. A working sync of the four databases is two seconds.

- **The tests run the real script against a stubbed pacman and timeout,** and
  the one that matters took two goes to measure anything. Two runs started at
  the same instant do their setup together and never collide; a marker file of
  one name is replaced by the run that deleted it, so the first finds somebody
  else's and calls it its own. Staggered by 150ms with a marker per run, it
  fails against the old fixed directory with the exit code the seats reported.

## 0.12.0

**Files from the host now have a way into a seat.** Every other route into a
seat comes from somewhere else: Flathub, an address, another seat. What somebody
already had on their own disk had none, and the answers were `incus file push`
at a terminal or a share to set up on both ends. Asked from a machine with an
emulator installed in a seat and its saves and mods sitting on the host.

**Seats do not have to be built again.** The recipe is unchanged at generation
35, and `~/Downloads` has been in every seat since long before this. Restart the
daemon and the panel is there.

- **A Files panel on every seat card.** Drop a file or a whole folder on it, or
  pick one with the two buttons, and it goes into the player's `~/Downloads`
  inside that seat with the folder it came in kept, which is what a save is: a
  directory named after a title id, and a mod is a tree. There is a progress
  line while it goes up, because a folder of games is minutes of somebody's
  uplink and a page that says nothing for that long reads as one that did
  nothing.

- **Downloads and no further, on purpose.** Where a save belongs differs per
  emulator, per install method and per title. A daemon that wrote into those
  would have to know all three and would be wrong about them after the next
  release of any one of them. From `~/Downloads` the player moves it with the
  file manager the seat already has, and an AppImage does not even need that:
  the sweep that already adopts what is downloaded inside a seat adopts this
  too, and it turns up in Moonlight within a minute.

- **Nothing is held on the way through.** The parts of the upload are read one
  at a time and streamed straight into the container, so a drop of any size
  costs the daemon no memory and the host no temporary copy. `ParseMultipartForm`
  would have written every part to the host's disk first, which is the wrong
  disk and twice the space.

- **The name of every file is checked rather than repaired.** A path that is
  absolute, holds `.` or `..` or an empty component, is hidden at the top level,
  carries control characters, is not valid UTF-8, or is longer or deeper than a
  path may be, is refused and named. Go's own `Part.FileName` is deliberately
  not what is used: it applies `filepath.Base`, which turns `../../etc/passwd`
  into a file called `passwd` and writes it. One refused name costs that file
  and not the drop.

- **The restart screen appears when the restart is started from the Host
  dialog.** It always did what it was told and never showed it: a dialog opened
  with `showModal` is in the top layer, where nothing the page paints can reach
  it, so the overlay was drawn underneath and the page simply reloaded half a
  minute later. The same button in the banner at the top has always worked,
  which is what made it look like two buttons. `showFarewell` had already met
  this wall and closed the dialog by name; that is one rule in one place now,
  and the login form uses it too.

## 0.11.0

**A seat has two menus and only one of them was being kept honest.** Reported
against 0.10.0 from a running machine: Discord installed from the web interface,
and then not in the launcher inside the seat. Two unrelated causes that look
identical from a couch, and neither of them says the launcher is the reason.

**Seats have to be built again.** The recipe is at generation 35, so every seat
is marked stale and wants provisioning. A machine that has not yet rebuilt for
0.10.0 pays for both in the same pass.

- **The launcher could not see any flatpak the player installed.** Their desktop
  entries live under `.local/share/flatpak/exports/share`, which is in
  `XDG_DATA_DIRS` in `polyseat-sway.service` and nowhere else. The launcher is
  also opened by a Sunshine prep command, which is what picking Desktop in
  Moonlight does, and that one inherits Sunshine's unit and falls back to the two
  system directories. So the menu listed what the distribution had installed and
  nothing else, while `flatpak run` started the same application from a terminal
  without complaint. `polyseat-launcher` sets the variable itself now, the way it
  already sets `XDG_RUNTIME_DIR` and `WAYLAND_DISPLAY`: its callers do not agree
  about the environment, and one of them arrives with no session environment at
  all. The `env` block in `apps.json` fixed the `PATH` half of this same problem
  and never the other half.

- **What was installed afterwards was missing from a menu already on screen.**
  fuzzel reads the desktop entries once, when it starts, and the session opens
  one and leaves it sitting on the overlay layer. `show` does nothing while one
  is running, so a flatpak installed after that stayed invisible until somebody
  happened to dismiss the launcher and open it again. There is a `refresh` verb
  now, and the daemon calls it after an install or a removal, beside the call
  that rebuilds Moonlight's list. Moonlight's list was already being kept up to
  date; this is the same thing for the menu on the other side of the stream.

- **refresh restarts the launcher only if one is open.** An install finishing
  while somebody is playing must not put a menu over their game, and a menu one
  entry out of date is the smaller of the two failures. `hide` waits for the
  process to actually be gone as well, because `pkill` returns before that and
  `show` does nothing while one still runs, which made the restart a race that
  closed the launcher and put nothing in its place.

- **Three tests, and all three fail without the change.** The environment fuzzel
  really gets when Sunshine opened it, rather than the script containing the
  right word, and both halves of what `refresh` has to do. The stubs for it
  answer from state the script can change, so a `refresh` that did nothing at all
  cannot pass them.

## 0.10.0

**Flatpak in a seat has to be paid for differently now.** Upstream removed the
thing this project was using, on a Wednesday, and the first sign of it here was
that a brand new seat installed no packages at all.

**Seats have to be built again.** The recipe is at generation 34, so every
existing seat is marked stale in the interface and wants provisioning again.
That is a few minutes per seat and it is not optional: a seat built by
generation 33 still has the removed package installed, and its next update would
stop on it.

- **A new seat installed nothing, and said `target not found: bubblewrap-suid`.**
  bubblewrap 0.12.0 removed the setuid build outright on 2026-08-26, and Arch
  dropped the `bubblewrap-suid` package the same day. A seat syncing a package
  database from after that date asks for a package that no longer exists, pacman
  refuses the whole transaction over the one missing target, and so not one of
  the sixty-odd session packages arrives. Nothing about the seat is wrong; the
  package simply stopped existing between one build and the next.

- **Seats carry `security.nesting=true` instead.** This is the fix that
  `docs/security.md` has described since M4 as the obvious one and declined to
  take, in favour of a setuid bwrap. The reasoning behind that preference has
  not changed and no longer has anywhere to go: the setuid build was deprecated
  in 0.11.2 after CVE-2026-41163 and is gone in 0.12.0, so keeping it would mean
  building an abandoned version with an unfixed advisory in every seat. One key
  on the container is the smaller thing to own than that. What it widens, and
  what it does not, is written out in `docs/security.md`.

- **Provisioning removes the setuid package where it finds one.** It is orphaned
  now that nothing carries it, and it conflicts with the plain `bubblewrap` that
  replaces it, which pacman will not resolve on its own. Provisioning takes the
  old one out with `-Rdd` and the same transaction puts the plain one back.

- **Proton is not involved in any of this**, in either direction. The mount that
  fails needs `--unshare-pid`, Steam's pressure-vessel does not use it, and
  flatpak does. That was true when the setuid binary was the answer and it is
  true now.

## 0.9.1

**Installed games went missing from Moonlight.** Reported against 0.9.0 from a
running machine: five of six Steam titles in the list, and the sixth an
ordinary game that had been playable an hour before. It looks exactly like a
limit on how many apps a client will show, which is what it was first taken
for, and it is not one. There is a limit, at sixty, and it says so in the log
when it bites.

**Seats are not touched by this.** Nothing here changes how one is built, so an
existing machine updates with a restart and no seat has to be provisioned
again. The list is rebuilt the next time nobody is streaming, which is the
soonest Sunshine can be told to reread it without ending somebody's session.

- **`StateFlags` is a bitfield and the scan compared the whole of it against
  4.** Fully installed is bit 4, and a title carries more than that bit the
  moment anything else is also true of it: 6 with an update waiting, 68 while
  it is running, 1028 while an update is starting. Every one of those is a game
  whose files are on the disk and which Steam will start, and every one of them
  was dropped without a word. The installed bit now has to be set, and none of
  the three that say the files are not really there: 1 uninstalled, 32 files
  missing, 128 files corrupt. An update waiting is deliberately not among them,
  because picking the game starts Steam, which updates it and then runs it.

- **A game on a second drive was never looked for.** The scan read the two
  directories it knew about, and where Steam keeps its other libraries is
  written in `libraryfolders.vdf` and nowhere else. That file is now read, from
  the two known directories rather than from the ones it names, because Steam
  writes the whole list into each of them. Nothing changes for a seat with one
  library, which is every seat that has only ever used the shared one.

- **Both are tested by running the scan rather than by reading it.** It is
  Python inside a Go string, so checking it for the words it contains is not a
  test, and neither of these faults is one line further out than the comparison
  that caused it.

- **The hardware report says which package manager the host has.** `PRETTY_NAME`
  says "Linux Mint 22"; this says whether anything in `host/` knew what to do
  with it, which is the question a report from a machine that is not the
  author's is being asked. An "unknown" on a machine plainly based on Debian is
  the report saying where to look.

- **The hardware issue template asks what the host runs**, and names Debian and
  Fedora beside AMD as paths nobody has run. Three independent gaps rather than
  one, and a machine that is two of them at once is doubly worth hearing about.

- **`host/distro.sh` no longer carries a version number it never read.**
  Nothing branches on one: whether Incus is in the repositories is answered by
  asking the repositories, which does not go stale the way a table of release
  numbers would. What shellcheck asks for is now said rather than suppressed
  wholesale.

## 0.9.0

**Debian and Fedora hosts.** Asked for on Reddit, where the Arch requirement was
the first thing raised every time this was posted. The host scripts now work out
which of the three package managers this machine has and speak that one, and the
release carries a `.deb` and an `.rpm` beside the Arch package.

**Seats are not touched by this**, and that is the whole reason it was a small
job rather than a rewrite. A seat is an Incus container built from
`archlinux/current` on every host, so every `pacman` call in the daemon runs
inside a container and means the same thing whatever the machine under it runs.
An existing machine updates with a restart and no seat has to be provisioned
again.

**Arch is still the only one that has been run on real hardware.** Debian and
Fedora are covered by `host/test-distro.sh`, which replaces every package
manager with a script that records how it was called; that proves the right
commands are issued with the right arguments and not that the resulting machine
works. Nobody has installed the `.deb` on a Debian box or the `.rpm` on a Fedora
one. This is the same shape of gap `docs/amd.md` describes, and it is written
down here rather than discovered by whoever goes first.

- **`host/distro.sh` is the table, and it is the only place that branches.**
  Everything in `host/` that said `pacman` asks a function instead, so a fourth
  distribution is a row rather than an edit to five scripts. `ID` in
  `/etc/os-release` decides, then `ID_LIKE`, which places CachyOS, EndeavourOS,
  Mint and Rocky without naming any of them.

- **A machine that is none of the three is refused before anything changes.**
  There was no check at all until now: a Debian host got as far as the first
  `pacman` call and died with `pacman: command not found` in the middle of a
  step, which reads like Polyseat is broken rather than like this machine is not
  one it knows. It now says what it found and what is supported, and stops.

- **Refreshing before installing is per distribution, not per taste.** Arch
  still does not, because `-Sy` and then an install without an upgrade is the
  partial upgrade Arch warns about. Debian does, because it has no such hazard
  and it has the opposite one: an install against lists fetched months ago fails
  on a 404 for a version that has since been superseded. `dnf` refreshes itself.

- **Removing leaves dependencies alone on all three, and one of them had to be
  told.** `pacman -R` rather than `-Rs` and `apt-get remove` both do it by
  default. `dnf` ships `clean_requirements_on_remove=True`, so a plain
  `dnf remove polyseat` behaves like `pacman -Rs` and would take Incus, and
  every container on the machine with it, off a host where Polyseat pulled it
  in. That is asked for outright now, and the test that holds it down is the
  reason this was noticed before shipping rather than after.

- **The NVIDIA driver is offered on Arch and described elsewhere.** On Arch the
  module package name follows from the kernel package, so `prepare.sh` derives
  it and offers to install it, exactly as before. Debian builds the module with
  DKMS and Fedora with akmods, from packages whose names carry a driver branch
  that moves, and guessing one wrong leaves a machine with no graphics at all.
  Those two are told what to type. A script that refuses to install a graphics
  driver it cannot name with certainty is behaving correctly.

- **No NVIDIA package name is written into this project.** Both places that name
  one work it out on the machine instead, which is shorter than a table and
  cannot go stale. The 32 bit hint reads which package owns the 64 bit
  `libnvidia-encode.so.1` and puts this distribution's suffix on it — so it
  lands on `libnvidia-encode1:i386`, `xorg-x11-drv-nvidia-libs.i686` or
  `lib32-nvidia-utils` without being told any of them, and it cannot name the
  wrong driver branch because it is reading the branch already in use. The
  driver hint has nothing installed to read, so it asks the repositories which
  of the plausible names they carry and prints one that will resolve.

- **A repository that is not enabled is now said out loud.** When that search
  comes back with nothing, on both Debian and Fedora it means the NVIDIA
  packages are in a repository that is off by default, so the machine is told
  that non-free or RPM Fusion is not set up rather than being handed a package
  name that would not resolve. That is the more useful of the two answers and it
  was not available while the names were hard coded.

- **Whether the 32 bit driver userspace is present is asked of `ldconfig`**
  rather than of the package manager. What matters is whether the library is
  there for `nvidia-container-toolkit` to mirror into a seat, not which package
  put it there, and the three distributions name that package three ways while
  the library has one name everywhere.

- **The two prerequisites that need a repository the distribution does not ship
  are named before anything is installed.** Incus is in Debian 13 and not in 12;
  `nvidia-container-toolkit` is in neither. `polyseat-prepare` says where each
  comes from and stops, rather than adding a repository on somebody's behalf.
  Which repositories a machine trusts is not an installer's decision.

- **The `.deb` and the `.rpm` come from one description**,
  `packaging/nfpm.yaml`, built by `packaging/build-packages.sh` and attached to
  every release by a second job in the packaging workflow. The PKGBUILD is not
  generated from it and will not be: one builds from source on the machine
  installing it and the other describes a binary already built. What has to
  agree is the file list.

- **The update button offers the file that belongs to this host.** The daemon
  works out its own family in `internal/hostpkg`, looks for that one asset on
  the release, and installs it with that package manager. A host whose package
  manager is none of the three is told there is a newer version and is not
  offered a button that could not work, which is a different sentence from "that
  release has no package" and now says so.

- **`host/test-distro.sh` is new and CI runs it.** Eighty checks against stubbed
  package managers, needing no root, no network and nothing installed. It is
  what makes the two rows nobody here runs into something other than hopeful
  prose, and it is where the `dnf` dependency default was caught.

## 0.8.1

**A seat's Updates row said things that had stopped being true.** Two ways into
the same fault, both reported from a running machine within an hour of 0.8.0.

**Seats are not touched by this.** Nothing here changes how one is built, so an
existing machine updates with a restart and no seat has to be provisioned again.

- **An updated seat went on listing what it had just installed as waiting.** The
  update did the work, restarted the session, and never looked again, so the
  card kept drawing the reading taken before it until the six hour timer came
  round or somebody pressed the button. Three moments take a look and the third
  was added last and forgotten. They now go through one place that writes the
  answer and the time together, and the update reads the seat again rather than
  assuming: a package that did not upgrade, or one published in the minutes the
  update took, is still reported.

- **A started seat went on saying it was switched off.** Worse than the first,
  because it was never a finding. "The seat is not running" is a fact about the
  present, and a fact about the present goes out of date the moment the present
  moves. It is no longer written into a reading at all: the check answers with
  a refusal instead, which cannot outlive anything.

- **A stopped seat now keeps what was last found in it**, with the row saying
  how long ago. Old is not the same as wrong, and a usable answer was previously
  replaced with a note about the seat being off.

- **A seat that comes up having never been asked is asked shortly after**,
  rather than waiting out the rest of a six hour interval it spent switched off.
  In the background and one pass at a time, because the sweep that notices runs
  every ten seconds and must not do network work.

- **Both buttons appear only on a running seat.** Neither can do anything to a
  container that is not up, and Update software could previously be offered to a
  stopped seat on the strength of a reading from when it last ran.

- **Waiting looks like waiting.** Checking a seat spins inside its own button,
  which is where the wait belongs: the check reads one seat and leaves the rest
  of the interface usable, so it deliberately does not mark the card busy.
  Restarting the daemon takes the whole page instead, with a note on what a
  restart does to a seat and a reload when it is back — that one takes the API
  with it, so every card behind it stops being true and none of them know.
  Before this the cards stayed up and a pill in the corner said "reconnecting".

- **Coming back is not the same question as answering.** The restart is
  scheduled a second out through a transient systemd unit so the request is
  answered before the process dies, which means the first reply comes from the
  old process. A reload against that lands on a page whose daemon vanishes
  underneath it, so a success counts only once the daemon has been seen to go.
  After two minutes it stops waiting and says which commands to look with.

## 0.8.0

**A seat now says when the software inside it has fallen behind, and can be
brought up to date without being rebuilt.** Nothing was noticing this before.
Sunshine and the seat's distribution packages were installed while the seat was
provisioned and then left alone, so a seat built in one month kept that month's
Sunshine until some unrelated recipe change happened to rebuild it.

**Seats are not touched by this.** The provisioning recipe is unchanged, so an
existing machine updates with a restart and no seat has to be provisioned again.

- **The two kinds of behind are different and are now shown apart.** The
  existing "out of date, rebuild this seat" is `Generation`, a constant in this
  source, and it means the daemon's own recipe moved on. The new "Updates" row
  means Sunshine or the distribution published something since this seat was
  built. Rebuilding never noticed the second one, and there was nothing else
  that did.

- **What it costs to ask, and when.** Every six hours, one request to GitHub for
  the published Sunshine version shared across all seats, and a `pacman -Sy`
  inside each running seat against a *separate* database, which is what
  pacman-contrib's `checkupdates` does. The separate database is the point: a
  plain `-Sy` would leave the seat in the partial upgrade state that breaks an
  Arch system the next time anything is installed into it.

- **Never while somebody is playing.** The check is skipped for a seat being
  streamed from, because it pulls several megabytes over the same network the
  stream goes out on, and the update itself refuses outright rather than
  deferring: it restarts the session, and a button somebody pressed deserves an
  answer rather than a game ending minutes later.

- **An answer that never came is not evidence.** A seat is only offered an
  update where both versions are known. Without that guard a machine that cannot
  reach GitHub reports every seat as behind and offers to install the version
  already there, and a failed lookup is cached for the full interval so an
  offline host does not ask once per seat per sweep forever.

- **Asking is a button too, not only a timer.** "Check for updates" is on every
  built seat and answers straight away, because a six hour timer is right for
  noticing and wrong for a question somebody is currently asking. It drops the
  cached GitHub answer first, so "now" means the whole question rather than a
  fresh look at the seat compared against a version from five hours ago. It
  reads and changes nothing, which is why it is always available where the
  update itself is offered only when there is something to install.

- **The Updates row is there in every state.** It first appeared only when
  something was waiting, which left "nothing waiting" and "never asked" as the
  same blank space on the card. It now says which, and when the seat was last
  asked.

- **The update runs the provisioning steps rather than a second copy of them.**
  So a seat updated this way lands where a freshly provisioned one would, and
  the `--assume-installed` flags that keep a plain `pacman -Syu` from colliding
  with the injected NVIDIA driver stay fixed in the one place they already were.

## 0.7.1

**The resolution and the Streaming row did not move when somebody started,
paused or ended a stream.** They caught up whenever something else happened to
change, which on a quiet host could be minutes.

**Seats are not touched by this.** Nothing here changes how one is built, so an
existing machine updates with a restart and no seat has to be provisioned again.

- **A sweep pushes what it learned, not only what it renamed.** The page reloads
  on a pushed change and on nothing else, and the sweep decided whether to push
  by comparing the seat's *state* — which is precisely what does not move here.
  The seat was running before the stream and is running after it. What moved was
  the output, the session and whether somebody is connected, and none of the
  three was ever compared. The seats named as in use under the daemon's own
  restart button were stale for the same reason.

  So the reading is compared rather than the state: everything a sweep learns
  that the interface then shows, in one string. A field nobody remembers to
  compare is how this reads wrong, and a field added to the sweep is added to the
  comparison by being read at all. When the sweep is late, so is the whole card.

- **A reading that failed no longer blanks the resolution.** Reading the output
  answers with nothing for every failure it has, and that was written down
  unconditionally. Harmless while nothing was pushed; with this release it would
  have taken the resolution off the card on one exec that timed out and put it
  back ten seconds later. It is the rule the stream is already read under: a seat
  that was not asked successfully has not answered.

- **A stopped seat no longer claims a resolution.** That field is what the screen
  is running at *now*, so a seat that had been streaming at 2560x1600 went on
  saying so after it stopped. A container that is not running has no output, the
  same thing that is already said about its stream.

## 0.7.0

**A seat being built for the first time could not finish.** It stopped on the
shared library, and Flathub had quietly gone the same way four seconds before
that:

```
! Flathub could not be added, installing new software in this seat will not work yet
  error: mkdirat: Permission denied
! starting failed: library: taking over Steam's library folder: mkdir: cannot
  create directory '/home/player/.local/share/Steam/steamapps': Permission denied
```

**Seats have to be provisioned again.** The provisioning generation went up, so
the interface marks every existing seat stale and offers to build it again. That
is a few minutes per seat rather than a restart, and it is how a seat built while
this was broken gets repaired.

- **The player owns their own home again.** Setting Steam's default Proton wrote
  its configuration with `install -d -o uid -g uid` in front of it, and install
  applies the ownership it is given to the last component only. Every parent it
  had to create came out belonging to whoever ran it, which is the daemon, which
  is root — so `.local`, `.local/share` and `Steam` were root's, the player owned
  nothing but the leaf, and the two things in a seat that add something of their
  own beside what the daemon put there failed on the same permission at once.

  Only ever on a first build, which is why it went unseen for as long as it did.
  A seat that had already run Steam had those directories from Steam itself and
  there was nothing left for install to create.

  The call is gone rather than corrected. Writing the file already creates every
  missing directory through the Incus file API, and that carries the player's uid
  down all of them.

- **A seat built while it was broken is repaired when it is provisioned again**,
  before the flatpak step and before the library, by handing back the four
  directories on the way to Steam's configuration wherever they are not the
  player's already. Each one is named in the seat log as it is handed back.

  Not recursive, deliberately: those four are the whole of what the bug could
  create, everything written inside them went in through the file API with the
  right uid on it, and Steam's `steamapps` is where the shared pool is mounted,
  which belongs to the host and to every other seat sharing it.

  This is also why the generation went up rather than leaving it to the seats
  that visibly failed. With the shared library off, the step that stopped the
  build here returns early, so a seat could come up working and silently without
  Flathub, and would never have been provisioned again on its own.

## 0.6.3

**The daemon greyed out its own restart button on a host where nothing was
running.** Under the words *"Restart when nobody is playing"*, with one seat,
stopped, never built.

- **A seat that is not running is no longer counted as somebody playing.**
  `streamUnknown` is the zero value of the type, and the reading was only ever
  assigned inside the branch that runs when Sunshine is active, so a seat whose
  Sunshine was not up recorded "cannot tell" instead of "not streaming". Every
  seat passes through exactly that state: while one is being built its container
  runs and Sunshine does not.

  Then it latched. The poll returns before reading anything when the container
  is not running, so a seat that stopped in that state was never read again and
  went on saying "cannot tell" for the life of the daemon. Everything that must
  not disturb a stream treats that like a live one, which is right while a seat
  is up and wrong once it has stopped — so one seat whose build had failed was
  enough to block the restart, that seat's app list and its software management
  at the same time.

  A container that is not running has no stream, which is the one thing here
  that can be said without asking anybody, so stopping and disappearing both
  drop what was believed. And Sunshine not running is now an answer rather than
  a silence: the seat was asked and what it said settles the question. Only a
  seat that could not be asked at all leaves the last belief standing, which is
  the caution that was meant there and had been guarding the wrong case.

## 0.6.2

**A seat no longer stops being built because a mirror went quiet.** That was the
most common way for a build to fail and it never had anything to do with the
seat.

- **A package transaction is tried three times**, five seconds apart, with a line
  in the seat log each time so it is not done behind anybody's back. The failure
  it is for:

  ```
  error: failed retrieving file 'speexdsp-1.2.1-2-x86_64.pkg.tar.zst' from
  mirrors.kernel.org : Operation too slow. Less than 1 bytes/sec transferred
  the last 10 seconds
  warning: too many errors from mirrors.kernel.org, skipping for the remainder
  of this transaction
  error: failed to commit transaction (failed to retrieve some files)
  ```

  pacman is doing the right thing there — it gives up on a mirror that has gone
  quiet rather than hanging on it — and the transaction ends because the files
  it still wanted were only on that one. What followed was ten minutes of
  provisioning thrown away and a person pressing the button again. "For the
  remainder of this transaction" expires when the transaction does, so a second
  attempt gets a fresh choice of mirror.

  Only when the output looks like the network. A package that does not exist, a
  file another package owns, a signature that does not check out: those are
  answered once, because trying them three times would take three times as long
  to say the same thing. The three transactions that download go through it; the
  one that installs a file already on disk does not.

- **The uplink tests from 0.6.0 were reading this machine's network.** They fake
  the four questions the choice asks and it asks five: whether an interface is a
  port of a bridge went to the real `/sys`. They passed until a machine had
  `lan-bridge.sh` run on it, at which point the `enp4s0` they invent collided
  with a real card that had become a port of `br0`, dropped out of its own
  candidate list, and two tests quietly started proving something else. Both CI
  runs before this were green, because a GitHub runner has no `enp4s0`.

## 0.6.1

**The interface could be showing a state from minutes ago and had no way to
know.** `/api/state` went out with no cache headers at all, so a browser was
free to keep it — and Firefox did.

- **Every API reply now says `no-store`**, the same header the static files have
  carried all along. Without it the page read its whole picture of the machine
  out of a cached copy: the daemon found 0.6.0, logged it, and answered every
  "Check now" with the release, while the page went on saying *"It has not
  managed to ask yet"* from before its first check.

  The two halves disagreed because only one of them was live. A POST is never
  served from a cache, so the button reached the daemon every time and the
  journal showed a working check; the refresh that would have shown the answer
  came off disk. Nothing failed and nothing was logged, which is why this took a
  while to find — it was proved in the end from the page itself, by making the
  same request twice with `cache: "reload"` on the second.

  It made the update button do nothing at all, which is the symptom 0.4.3 had
  and an unrelated cause. A page open on any earlier version needs one reload
  with the cache bypassed, or a daemon carrying this fix, before it will show
  anything new again.

## 0.6.0

**A machine on wifi with an ethernet port can run Polyseat, and nothing has to
be typed for it.** Which is most machines: the port is all a seat needs, since
what it wants from the card is a segment to be a host on and not a way to the
internet.

**Seats are not touched by this.** Nothing here changes how one is built, so an
existing machine updates with a restart and no seat has to be provisioned again.

- **The uplink is chosen in one place**, `seat.Uplink`, and three things used to
  choose it separately. The daemon read `"uplink"` and fell back to the default
  route; `polyseatd -report` worked it out again in its own words;
  `host/lan-bridge.sh` read only the default route, under a comment claiming it
  read the uplink "the same way the daemon reads it, so the two cannot
  disagree". On a machine whose route out is wireless and whose seats hang off a
  wired card, they disagreed completely: the script worked on the wifi and
  refused.

  `polyseatd -uplink` prints the answer, with the reason on standard error, and
  needs neither root nor a running daemon. The script asks it and only works the
  question out itself when there is no binary to ask. A binary too old to know
  the flag is told apart from one saying there is no uplink, by the exit status,
  so an upgrade halfway through falls back rather than concluding the machine has
  no network.

- **A wired card with a cable in it is taken when the default route is
  wireless.** That is the whole feature above, and it happens only where there
  is one answer. Two wired cards with cables is a decision about which network
  the seats belong on, and guessing it produces seats Moonlight cannot see, so
  the interface names them and `"uplink"` settles it. A card with no cable is
  never chosen: a seat given one comes up, looks healthy and never gets an
  address.

- **Bridging works in that arrangement too.** The bridge is built over the
  seats' card rather than over whatever carries the route out; it is given
  `never-default`, so the machine keeps routing over wifi instead of quietly
  moving onto the card the seats hang off; and it is no longer judged on whether
  a gateway answers over it, which would have rolled a correct run back. What
  the daemon reads afterwards follows by itself, whichever way the uplink was
  decided: a configured interface is followed to the bridge it has become a port
  of, and an automatic choice sees the port drop out of the candidates while the
  bridge stays.

- **The interface says when the uplink is one no seat can use.** It showed the
  name and whether it was a bridge, which on a wireless machine reads as "your
  seats are isolated" when the truth is that no seat on it can have a network at
  all. 802.11 carries one MAC address per association, so a macvlan is refused by
  the driver and bridging would need 4-address mode at both ends, which ordinary
  access points do not do. `prepare.sh` has warned about this since it existed
  and `polyseatd -report` prints it; neither is where somebody looks after
  pressing a button that did nothing. The warning names the way out, and the
  state carries the reason as well as the name, because a host that hands its
  seats the ethernet port beside its wifi is doing something nobody typed.

- **The seat editor offers the bridge instead of pointing at another dialog.**
  The checkbox is no longer disabled on a plain interface. The preference is
  real and is stored; what a bridge decides is whether it does anything, and
  saying so is more honest than a box that cannot be ticked. Ticking it offers
  the button, which saves the seat first — the tick that led to pressing it
  would otherwise go with the dialog — and then hands the log to the panel that
  owns it rather than growing a second one.

## 0.5.0

**The uplink can be bridged from the interface.** It was a script, a terminal
and a warning to run it from a keyboard attached to the machine, and its last
word was a list of seats it had stopped and deliberately would not start again.
Both halves are gone. The button is in the host dialog under *The uplink*, and
the thing that starts a seat properly is the thing that presses it.

**Seats are not touched by this.** Nothing here changes how one is built, so an
existing machine updates with a restart and no seat has to be provisioned again.

- **Put the uplink on a bridge**, and take it off again, from the host dialog.
  It runs `host/lan-bridge.sh` as `polyseat-lan-bridge` and reports it a line at
  a time, the same way preparing a machine does and for the same reason: the
  script is the one copy of the procedure, it is where the rollback lives, and a
  second implementation of it in Go would mean one of the two is wrong and
  nobody knows which.

  `"web_lan_bridge": false` takes it off the page for a machine whose seats are
  not all for people in the same room. The interface password is asked every
  time regardless of `update_needs_password`, and the reason is not that this
  cannot be undone — it is the one host action that is undone by pressing the
  other button. It is where the page can be. A seat's own browser reaches this
  interface over the management bridge, so without that question a session
  opened inside a seat is a session that could hand that seat the LAN it was
  kept off.

- **The seats come back on their own, and after a failed run too.** The script
  stops every seat before it touches the interface, because the kernel refuses
  to make an interface a bridge port while a macvlan hangs off it, and a seat's
  macvlan counts even from inside its own network namespace. It then prints the
  names rather than starting them, because `incus start` brings a container up
  and leaves the compositor, Sunshine, the audio stack, the Moonlight app list
  and the wait for an encoder to somebody else.

  That somebody is the daemon, which is the whole reason this is worth a button
  rather than a shortcut for typing. It reads which seats are up before anything
  starts, and starts them again through its own start path when the run is over.
  Including when the run failed: a failed run has already stopped them and put
  the network back, and seats left down after a failure is the worse outcome
  rather than the safer one.

- **A bridged uplink survived a reboot by luck, and the luck has run out.** This
  is the fault behind "the internet was gone after a restart and I had to pick
  the right adapter by hand", and it was in the script rather than in the
  bridge.

  Most machines have no saved NetworkManager profile for their wired interface.
  NetworkManager invents one, keeps it in `/run`, and builds it again from
  scratch at every boot. The script wrote `connection.autoconnect no` to exactly
  that profile, with a comment explaining that this was to stop it racing the
  bridge port at the next boot. The comment described the intention correctly
  and the setting was thrown away with the file at shutdown. What came up next
  boot was two profiles wanting the same interface, and whichever won decided
  whether the address landed on the bridge or on the bare card.

  It is deleted now instead of switched off, which is what NetworkManager itself
  understands: a default wired connection that is deleted puts its device in
  `/var/lib/NetworkManager/no-auto-default.state` and is never invented again.
  Exactly one profile can claim the uplink after that. `--undo` writes a real
  saved profile in its place rather than waiting for the invented one to come
  back, the port connection carries a priority and unlimited retries so a switch
  that is not forwarding yet costs a second attempt rather than the network, and
  `--check` has gained the line that would have found this in the first place:
  how many profiles want the uplink at boot, where one is the only good answer.

- **`polyseat-lan-bridge` is placed by the checkout installer too**, into
  `/usr/local/bin`. Not tidiness: the daemon looks it up by name, `/usr/local`
  first and `/usr` second, and a daemon built from a checkout has no way to find
  the checkout it came from. The rule is the same one `polyseat-prepare` and
  `polyseat-uninstall` follow — a script goes in when something looks for it —
  and `polyseat-check-hardening` still does not, because nothing does.

## 0.4.3

**The install button in the interface had never worked once.** Everything else
here is what made that hard to see.

- **The daemon did not recognise its own package.** Every release publishes one
  file, `polyseat-x86_64.pkg.tar.zst`, and the name carries no version on
  purpose: `releases/latest/download/<name>` is a permanent link only while the
  name is, which is what keeps the documented `curl` command from ever having to
  be edited. The matcher in the daemon was written one release earlier, against
  the versioned name makepkg produces, and it was not brought along when the
  published name changed in 0.3.4.

  Nothing failed loudly. The interface said "that release has no package
  attached to it, so it cannot be installed from here", which reads like a fact
  about the release rather than a fault in the reader, and every machine has
  been told that about every release since.

  **This release still has to be installed by hand**, because the daemon doing
  the looking is the one with the fault. After it, the button works.

- **The tests agreed with the parser about a shape that had stopped existing.**
  The recording they used was made before the rename, so they proved the matcher
  could read an answer GitHub no longer gives. The recording is now today's, and
  there is a second test that reads `.github/workflows/package.yml` and holds the
  name it uploads against the name the daemon looks for. A recording proves what
  GitHub said once; only that proves what it says now.

- **The Updates panel carries the buttons**, rather than a sentence saying where
  else to press one. It was pointing at the line at the top of the page, which
  is behind the dialog the panel is in: being told to press something that the
  thing telling you is covering. Installing and restarting are both there now,
  in the same states the banner shows, decided in one place so the two cannot
  disagree.

## 0.4.2

Words and the one place that cannot be looked up again. Nothing here changes how
a seat is built, so updating is a restart of the daemon and no more.

- **The submenu is called *Host* rather than *Machine*.** It holds preparing
  this machine, checking for a newer Polyseat and removing it, which are the
  three things that are about the computer the seats run on rather than about a
  seat, and "host" is the word this project uses for that everywhere else. The
  entries under 0.4.0 and 0.4.1 below name it as it was called then.

- **The text pacman prints after installing says less and says where to go.**
  It carried the AMD warning and the shared library's filesystem requirement,
  both of which the interface says on its own in front of the thing they are
  about, and it named the address as `<this machine>`. It now prints the address
  a browser can actually open — the IPv4 address on the interface carrying the
  default route, the host name when there is no route to ask — on a line of its
  own with nothing after it, which is what makes a terminal treat it as a link.
  `host/install.sh` and `host/prepare.sh` end the same way and are shorter by
  about half.

## 0.4.1

Two things that 0.4.0 put one click too far away.

- **Preparing the machine was only behind the *Machine* button.** On a host that
  the daemon could reach Incus on — one where Incus was already installed and
  initialised — the page came up as the ordinary interface and the one thing a
  new installation still had to do was in a dialog nobody opens first. The panel
  is now on the page itself, above the seats, whenever the machine has not been
  prepared or has no seats yet, and it moves back behind the button once there
  is a seat.

  Whether the machine is ready is answered from one fact rather than from a
  marker file the daemon writes: whether root has an idmap range in
  `/etc/subuid` and `/etc/subgid`. Nothing else on an Arch machine writes that
  entry, without it every container start fails with a message that names
  neither subuid nor Polyseat, and it is two small file reads.

  The empty seat list says the same thing rather than offering to add one: a
  seat built on a machine in that state is a container that cannot start.

- **A button that asks GitHub now**, under *Machine*, instead of waiting up to
  six hours for the next look. It says when the daemon last managed to ask,
  because on a machine that has been off the network since yesterday "nothing
  newer" and "nothing heard" look identical and are not the same answer, and it
  says plainly when it found nothing rather than leaving a silence. It needs no
  password: looking is what `update_check` governs, and installing is still the
  button that asks for one.

## 0.4.0

**Both ends of Polyseat's life move into the interface.** Installing it was four
commands and removing it was a command plus a checkout; it is two commands and
two buttons now. What could not move is what a package may not do and what
nothing else can do for it: `pacman -U` and `systemctl enable --now polyseatd`.

**Seats are not touched by this.** Nothing here changes how one is built, so an
existing machine updates with a restart and no seat has to be provisioned
again.

- **The daemon comes up on a machine that is not ready.** It used to exit when
  it could not reach Incus, and on a machine that has just installed the package
  that is every time, because Incus is one of the things preparing it installs.
  systemd brought it back five seconds later and the interface that exists to
  explain exactly this was the one thing that never came up. It now serves a
  smaller page from the same address with the same certificate and the same
  password, offering the button that fixes it, and restarts into the ordinary
  interface by itself once Incus answers.

- **Prepare this machine**, in that page and under *Machine* afterwards, runs
  `host/prepare.sh` and reports it a line at a time. The same file somebody at a
  terminal runs as `polyseat-prepare`, because two of it would mean one of them
  is wrong and nobody knows which. The one thing it cannot work out for itself
  arrives from the browser: whose account goes in the `input` group, which
  `sudo` answers by itself and a daemon started at boot cannot.

- **Remove Polyseat**, under *Machine*, with the same three choices the command
  has: the daemon, the seats with it, the shared library with those. It asks for
  the interface password every time, whatever `update_needs_password` says, and
  deleting seats needs the word typed out. `"web_uninstall": false` turns the
  button off.

- **`host/uninstall.sh`, installed as `polyseat-uninstall`.** The removal used to
  live inside `install.sh`, which meant a machine installed from the package had
  no way to remove its seats without cloning the repository. Three things in it
  are not obvious: it runs from a copy of itself, because pacman deletes the file
  bash is reading; it removes the package with `-R` and not `-Rs`, because the
  `s` takes Incus with it on a machine where pacman pulled Incus in as a
  dependency; and it stops the daemon before touching anything it owns, which is
  the order that keeps Incus out of a "Stopping instance" that never finishes.

- **The readme's own removal command was that same trap.** It said
  `pacman -Rns polyseat`, which on such a machine removes Incus, bpftrace and
  python. `test-package.sh` now checks that Incus and bpftrace survive.

- **Nothing runs two pacman transactions at once.** Preparing refuses while an
  update is installing and the other way round, and both the restart button and
  the watcher that restarts the daemon by itself hold off while a prepare is
  running: `KillMode=mixed` means a restart takes the whole control group with
  it, and a pacman killed halfway leaves a lock and a partly applied
  transaction.

- **`prepare.sh` stopped assuming a terminal.** No colour where nothing renders
  it, `POLYSEAT_INPUT_USER` for the account, `POLYSEAT_FROM_DAEMON` for the
  closing "now start it" that is wrong when it is already running. It still
  refuses to install a graphics driver without somebody there to say yes, which
  is why a machine with no driver still ends at a terminal.

- **`test-package.sh` takes the browser's path.** Install the package, start the
  daemon with no Incus on the machine, claim it over HTTPS, prepare it through
  the API, wait for the daemon to restart into the real interface, and remove
  Polyseat from that interface. The two checks worth naming: the password chosen
  while the machine was not ready is still the password afterwards, and the
  removal left Incus and bpftrace installed.

## 0.3.5

A review pass, and most of what it found had been true for a while without
anybody meeting it. Nothing here changes how a seat is built.

- **The interface told every package installation that the udev rule was
  missing.** The rule that keeps seat input devices off the host desktop goes to
  `/etc/udev/rules.d` from a checkout and `/usr/lib/udev/rules.d` from the
  package, and the check looked only in `/etc`. So a package install carried a
  permanent warning about a protection that was in place and working, and
  advised running `host/install.sh`, which a package install does not have.
  `polyseat-check-hardening` had the same fault and told people to copy a file
  out of a checkout. Both now look where udev looks. A security warning that
  cries wolf is worse than none, because the next one is not read either.

  `test-package.sh` and `test-install.sh` each knew the right path for their own
  half, which is why this survived: they checked where the file was, and never
  what the daemon said about it.

- **A daemon whose web interface died exited 0**, so `Restart=on-failure` never
  fired and `systemctl status` said "inactive (dead)" rather than "failed". It
  looked like somebody had stopped it on purpose. It now exits with the failure.

- **Shutting down warned that the seat manager had not stopped in time**, on the
  one path where it had stopped first. Its result had already been taken out of
  a channel that holds one, so the wait afterwards sat for its full fifteen
  seconds and then complained.

- **`Unpair` and `ReloadApps` ignored what Sunshine answered.** A refusal
  arrives as a status in the body with a 200 beside it, which `Pair` checks and
  the other two decoded into a value nothing read. The interface could report a
  device removed while it was still paired. `internal/sunshine` had no tests at
  all and now has ten.

- **The update banner could name the wrong version.** It read the version out of
  whatever the checker currently offered, so a release published between
  installing and restarting made it claim that newer one was installed and
  waiting. The daemon now records what it actually installed.

- **The interface ran `pacman` on every state request**, about a tenth of a
  second each, to ask whether the package owns the running binary. That answer
  cannot change without a restart, so it is asked once at startup.

- **Reading the log of a seat that does not exist created a record for it**,
  which meant a map that grew for as long as somebody kept asking.

- **The `uhid` boot entry ships with Polyseat** instead of being written by
  `polyseat-prepare` into `/etc`. `/usr/lib/modules-load.d` from the package and
  `/usr/local/lib/modules-load.d` from a checkout, both of which systemd reads,
  which means whichever installed it also removes it. The old copy in `/etc` is
  taken out on the way past. That was the whole awkwardness 0.3.3 had to explain
  in its removal message, and the message is shorter for it.

## 0.3.4

The package standing on its own, which 0.3.3 assumed and did not arrange.

- **One file on a release page, not two.** 0.3.3 published the package twice,
  under makepkg's versioned name and under a name with no version in it, on the
  reasoning that the second is what makes `releases/latest/download/` a
  permanent link and the first is what tells two downloads apart. In practice it
  is a question asked of everybody who arrives at the page, and the release
  already says which version it is. Only the unversioned name is published now,
  and `pacman -Qi polyseat` says which version arrived.

- **`polyseat-lan-bridge` and `polyseat-check-hardening` are in the package.**
  The readme named `host/lan-bridge.sh` and `host/check-hardening.sh`, and the
  package shipped neither, so it named two files the machine did not have. That
  went unnoticed while the readme offered a checkout as an equal way in. Neither
  is a development aid: the first turns the uplink into a bridge, which is what
  local multiplayer between the host and a seat needs, and the second reports
  the console and device exposures. `docs/installation.md` now carries the
  table of which script ships under which name.

- **The readme describes one way in.** Installing from a checkout is how you run
  a particular commit rather than a release, which is a thing contributors and
  people testing unusual hardware do, and it is in
  [CONTRIBUTING.md](CONTRIBUTING.md) with the rest of what a working copy is
  for. `host/install.sh`, `host/update.sh` and `--purge` are unchanged and stay
  supported.

## 0.3.3

Two ways in and two ways to update, where before there was one of each. Nothing
here changes how a seat is built, so updating is a restart of the daemon and no
more, and existing seats are untouched.


- **Updating is a button in the interface**, where Polyseat was installed from
  the package. One button installs and a second restarts, and they are two
  because replacing the binary leaves the running process untouched: installing
  is safe in the middle of somebody's game and restarting is not. The restart is
  refused while anybody is streaming and names them, which is the one thing this
  does better than `host/update.sh`, since that script has to work out what this
  page already shows.

  **It reaches root on the host**, which nothing else in the interface does, and
  that is written up under its own heading in `docs/security.md` rather than
  folded into a feature list. `"web_update": false` turns it off.
  `"update_needs_password": true` makes it ask for the interface password at the
  moment the button is pressed, which is off by default and worth one specific
  thing: a page left open on an unlocked phone cannot be turned into a root
  installation by somebody who picks it up.

  The browser never says what to install. The request carries no address, no
  version and no file, and every one of those comes from the daemon's own pinned
  view of GitHub. An asset outside this project's own downloads is refused
  before anything is fetched, and what arrives is checked against the checksum
  the release states, which catches a download that went wrong and not one that
  was meant to.

- **The built package is attached to every release**, so installing is
  `pacman -U` on a file rather than a clone and a build, removing is
  `pacman -Rns`, and upgrading is the same `pacman -U` again. Not the AUR, where
  accounts still cannot be registered, and it matters less than it sounds: the
  AUR distributes recipes, and installing from one means building it yourself,
  which `host/install.sh` already does and does better.

  Downloaded first and installed second, which is two commands rather than
  one because the packages carry no signature: `pacman -U` on a URL applies
  `RemoteFileSigLevel`, which is `Required` by default and looks for a `.sig`
  that is not there, while a file already on disk applies `LocalFileSigLevel`,
  which Arch ships as `Optional`. Signing them is the fix and needs a key that
  is published and trusted by hand, which is the same key a package repository
  would need. The daemon's own update button is unaffected: it downloads the
  file before it installs it, so it was always taking the local path.

  The install URL carries no version and never will, and the file is published
  under a name that carries none either, because `releases/latest/download/` is
  a permanent link only while the file name is permanent. A documented command
  that has to be edited at every release is one that is eventually wrong. Which
  version a download turned out to be is inside the file, where pacman reads it
  from and where `pacman -Qip` shows it.

- **`--uninstall` now removes `/etc/modules-load.d/polyseat.conf`**, the file
  0.3.2 started writing. It is host configuration this installer put in `/etc`,
  the same as the udev rule beside it, and leaving it meant a machine that goes
  on loading a module at every boot for something no longer on it. The module
  itself is left loaded: unloading it would reach past this installation, since
  uhid is also what bluez uses for HID over GATT. `pacman -Rns` cannot do the
  same, because `polyseat-prepare` wrote the file and the package does not own
  it, so the removal message names it and gives the line that takes it out.

- **CI parses the interface.** Sixty kilobytes of JavaScript were checked by
  nothing: a typo in it fails no build, no test and no vet, only somebody's
  browser, as a blank page with the reason in a console nobody has open.

## 0.3.2

One bug, on hosts where uhid is a module rather than built in, which is most of
them. Like the one before it, it happens at boot and looks like anything but
what it is.

Seats are untouched by this one. Nothing in it changes how a seat is built, so
updating is a rebuild and a restart of the daemon and no more.

- **The uhid observer restarted every thirty seconds, forever, on a machine
  where nothing had yet used a gamepad.** The observer attaches a kprobe to
  `uhid_dev_create2` so that a pad can be attributed to the container that
  created it as a fact rather than a guess. A kprobe attaches to a symbol the
  running kernel has, and where uhid is a module its symbols do not exist until
  it is loaded. Nothing loads it in time: `/dev/uhid` is a static node declared
  in `modules.devname` and created at boot by systemd-tmpfiles, and the module
  is autoloaded only when something first opens that node, which is the first
  seat that runs a gamepad. So the daemon starts seconds into boot, finds no
  symbol, and retries until somebody happens to plug in a pad.

  `host/prepare.sh` now loads uhid and writes `/etc/modules-load.d/polyseat.conf`
  so that it is loaded at the next boot too, which is the boot that matters.
  `sudo host/install.sh` is enough to pick this up.

  Worth describing because of how well it hides. The node exists either way, so
  every check passed and everything looked correctly installed, and the one
  place that would have said otherwise, the warning that reads "load the uhid
  module", tests for the node and therefore could never fire on the machine it
  was written for. Found on CachyOS 7.2.0, where `CONFIG_UHID=m`. It was never
  seen on the development machine because bluez had already loaded uhid there
  for HID over GATT.

  Nothing was broken while this was happening. Gamepads worked; the broker fell
  back to attributing them by name, which is the documented fallback and a
  heuristic rather than a fact.

- **A supervised helper can now be given up on.** `supervise.Failed` has existed
  and been documented since the daemon was written, and was set nowhere, so the
  supervisor could not stop trying. A helper may now name the exits that will
  still be true in thirty seconds, and the observer names the one that means
  this kernel has no symbol to watch. It says so once, in the log and in the
  interface, and stops. Brokers are unchanged and still retry everything, which
  is right for them: most ways a broker dies are ways it might not die next
  time.

  The interface now tells "gave up" and "not running" apart, because they want
  different sentences and the first one names a cause and a command.

## 0.3.1

One bug, on NVIDIA hosts, of the kind that is worth a release on its own
because it only happens at boot and looks like anything but what it is.

Seats are untouched by this one. Nothing in it changes how a seat is built, so
updating is a rebuild and a restart of the daemon and no more.

- **A seat started right after boot could come up with no GPU at all.** The
  card's device nodes are not made at boot; the driver makes them when something
  first opens the card, and on a machine that autostarts seats twelve seconds in
  that something is the container start itself. libnvidia-container mirrors the
  host's `/dev/nvidia*` into the seat and mirrors what exists at the instant it
  looks, so it lost a race it had started: `/dev/nvidiactl` was created two
  milliseconds before `/dev/nvidia0`, and both seats on this machine got the
  first and not the second. The daemon now makes sure the nodes are there before
  it starts a container, and refuses to start one where they cannot be made.

  Worth describing because of how it looked rather than what it was. The
  container ran, every library was in place, and nothing said the card was
  missing: `nvidia-smi` inside the seat answered "No devices found", Sway could
  not make a renderer, and its unit restarted 272 times. It affects NVIDIA hosts
  only. If a seat has ever come up without a picture after a reboot, this was
  probably it, and stopping and starting that seat was the cure.

## 0.3.0

Two ways in, and everything a stranger needs to install it and to tell us when
it goes wrong.

Seats are untouched by this one. Nothing in it changes how a seat is built, so
updating is a rebuild and a restart of the daemon and no more.

- **`sudo polyseatd -report` describes a whole installation in one go**, for a
  bug report: version, distribution, card and driver, Incus, whether the library
  filesystem can really share blocks, the uplink, every seat and which recipe
  built it, and the last 200 journal lines. It runs without the daemon, which is
  the point, because it is wanted most on a machine where the daemon will not
  start. It reads a machine and changes nothing, and it opens no password, key
  or certificate.
- **A seat record on disk says which layout it is in**, and a build refuses one
  it does not understand rather than reading it anyway. Records written before
  this field are the same layout by definition and keep working untouched. It is
  here now because a field like this is worth nothing added later: it cannot say
  anything about the records that came before it.
- **The interface says so on an AMD machine**, since that path has never been
  run on real hardware by its author and whoever opens the page has quite
  possibly not read the readme.
- `CONTRIBUTING.md`, `SECURITY.md` and issue forms that ask for
  `sudo polyseatd -report` first. Security problems have a private channel now
  rather than a public issue.
- **There is an Arch package**, in `packaging/aur/PKGBUILD`, built and tested
  against a fresh machine on every release. It is **not published**: new AUR
  accounts cannot be registered at present, so there is no account to upload it
  from, and this entry said it installs from the AUR before that was known.
  Nothing about the package is waiting on work. The installer is now two halves
  because of it, and that half stands on its own: only one of them can be
  packaged, since an Arch package may place files and may not initialise Incus,
  write to `/etc/subuid` or add an account to a group. That half is
  `host/prepare.sh`,
  which the package installs as `polyseat-prepare` and asks for after
  installing. The checkout install runs it for you and is otherwise unchanged.
- The daemon finds its input helpers under `/usr/local/lib` or `/usr/lib`
  without being told which, since the same binary is installed both ways.
- Continuous integration on every push: build, vet, gofmt, the tests, and
  `shellcheck` over the shell scripts. It makes itself a btrfs filesystem in a
  loopback file first, because a runner's disk cannot share blocks and the
  library tests would otherwise skip in silence and report green.
- `host/test-package.sh` builds the package and installs it on a fresh virtual
  machine, the way `host/test-install.sh` does for the checkout. It also checks
  the three things a package must not do.

## 0.2.0

Noticing that there is a newer version, and a way to take it.

Seats are untouched by this one. Nothing in it changes how a seat is built, so
updating to it is a rebuild and a restart of the daemon and no more. Anybody on
0.1.0 has to do that update by hand, since `host/update.sh` arrives with this
version rather than before it:

```
git fetch --tags && git checkout v0.2.0 && sudo host/install.sh
```

- **The interface says when a newer Polyseat has been published.** One request
  to GitHub every six hours, a line at the top when there is something to say,
  and nothing else: it never downloads and never installs. It sends nothing
  about the machine, and `"update_check": false` in the configuration turns it
  off, after which no request is made at all.
- Only a build sitting exactly on a release tag is told anything. A build from
  an untagged commit cannot be compared with a release, and being told to
  "update" to something older than what is running is worse than silence.
- **`host/update.sh`** does the update: fetch, check out the newest release, run
  the installer. It refuses a checkout with uncommitted work in it rather than
  stashing or forcing, and it waits for a moment when nobody is streaming,
  because installing restarts the daemon and that takes every seat's input
  broker with it. `--check` looks without changing anything, `--now` skips the
  waiting, `--tag` goes to a particular release.
- Doing it by hand is unchanged and still documented.

## 0.1.0

The first release, and the state the project was in when it stopped being an
experiment. Everything here has been run on the machine it was written on: one
Arch host with an RTX 4080, seats streaming 4K to Apple TVs over Moonlight,
installed and uninstalled from scratch once to make sure the instructions are
the instructions.

### Seats

- One click takes a seat from nothing to a running session: an Incus system
  container with headless Sway, its own Sunshine, its own PipeWire and its own
  Steam account, on a macvlan of its own so it is a host on the LAN and can use
  the standard Sunshine ports.
- The NVIDIA userspace that the container toolkit leaves incomplete is repaired
  during provisioning. Without it a seat comes up, streams and looks healthy
  while encoding on the CPU.
- AMD is built differently and more simply: Mesa and `vulkan-radeon` are
  ordinary packages inside the seat, nothing is injected across the container
  boundary, and Sunshine encodes with VA-API. **Never run on real hardware.**
  What was verified and what was not is in [`docs/amd.md`](docs/amd.md).
- Seats built by an older recipe are recognised as such. The interface names
  them and offers one button that brings every one of them forward.
- Pairing happens in the Polyseat interface for every seat, rather than in one
  Sunshine page per seat.

### Input

- Each client's keyboard, mouse and gamepad reach that client's session and
  nothing else, and the host desktop sees none of them.
- Ownership is decided structurally, from what the kernel says created a
  device, not from the name the device claims. The seat log says for every
  device which of the two it was.
- A gamepad is enough to use a seat: an on-screen keyboard, and a pointer on the
  sticks that turns itself on when the desktop is in front and hands the
  controller back to a fullscreen game. Its speed is a slider that takes effect
  while somebody is holding the pad.

### The shared library

- A game installed once is playable in every seat without being downloaded
  again. Each seat keeps its own fully writable copy and the copies share their
  blocks on disk through reflinks. Taking this machine's 69 GB library into the
  pool took 0.8 seconds and 432 KB.
- The pool is the seat's only Steam library, so there is nothing to choose in
  the install dialog and nothing to get wrong.
- The host's own Steam library is a member of the pool, both as a source and as
  a destination.
- Launchers other than Steam use `shared/`, one folder per game, which works for
  Heroic, Lutris and Bottles alike.
- Requires a filesystem that can share blocks. btrfs and XFS with `reflink=1`
  can, ext4 cannot. The daemon finds out by cloning a block rather than by
  trusting the filesystem's name, and says plainly when the answer is no. Seats
  work either way.

### The desktop in a seat

- Connecting lands on a desktop with a launcher, a bar and a file manager.
- Moonlight's app list and the seat's own launcher are generated from the same
  scan of what is really installed, with box art, so a game is in both menus
  without anybody making a shortcut.
- Software goes in from either end without a password and without root: from
  inside the seat, or from the Polyseat interface with a progress bar. AppImages
  count, which matters because many emulators are published no other way.
- Every seat carries Proton CachyOS beside Valve's own, from the project's
  GitHub releases rather than from a package repository, set as the default
  compatibility tool. It updates itself and waits for a seat that is neither
  streaming nor holding the files open.

### Picture and latency

- The seat's output is virtual, so it becomes the size and refresh rate each
  client asks for.
- The framerate is capped from outside instead of by turning vsync on: games
  stay uncapped and pay no vsync latency. Measured in a seat, 14866 fps uncapped
  becomes 60.00 fps at 0.03 ms of frametime jitter, against 0.40 ms for vsync.
- Measured from an Apple TV over wifi, one seat, 4K HEVC at 60: host processing
  latency 3.9 ms average, no frames dropped by the network.

### Host

- `host/install.sh` sets up a fresh machine: packages, the idmap range every
  container start needs, Incus initialised if nobody has, the daemon, the input
  helpers, the udev rule and one systemd unit. Tested against a fresh VM by
  `host/test-install.sh`.
- `--uninstall` leaves the seats alone, `--purge` takes them along and asks
  first, `--library` also removes the shared games. `host/reset-machine.sh` puts
  the machine back the way it was.
- `host/lan-bridge.sh` turns the uplink into a bridge, which is what local
  multiplayer between the host and a seat needs. It rolls back completely on any
  failure, because the first version of it took this machine off the network.
- Whether a particular seat can reach the host is a checkbox on its card.
- The interface is password protected, TLS only, and the first password is
  chosen by whoever opens the page first rather than generated into a log.

### Known limits

- **Arch based hosts only.** The installer queries pacman rather than pretending
  to be portable.
- **The AMD path has never run on real hardware.**
- **A host NVIDIA driver update needs seats to be provisioned again**, or
  Sunshine in them falls back to the software encoder. This does not apply to
  AMD, where the driver is a package inside the seat.
- **Nothing checks for a newer Polyseat.** Updating is checking out the tag and
  running the installer again.
- **A deleted seat's game directory stays on disk** and nothing in the interface
  shows it. That is deliberate, so nobody's games vanish quietly, but it means
  the space has to be found by hand.
- **Licences are not shared and cannot be.** Files being present does not mean a
  seat's Steam account may run them.
