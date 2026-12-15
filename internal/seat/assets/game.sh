#!/bin/sh
# Polyseat - start a game from Moonlight so that quitting it there ends it.
#
#   polyseat-game run COMMAND [ARG...]   start COMMAND in a scope of its own
#   polyseat-game stop                   end everything started that way
#
# Every game and launcher Polyseat puts in Moonlight's list is a detached
# command: Sunshine starts it and forgets it, because a launcher that hands the
# game to another process and exits would otherwise end the stream the moment
# it did. The price was that Moonlight's "Quit" ended nothing. Sunshine runs the
# undo of the entry's prep command when somebody quits, and nothing else, so
# the game went on running with nobody watching it, and a game without a way
# out of its own menu (Schlong, an Xbox title, has none) could only be ended
# from a terminal. Reported on 2026-12-15.
#
# **Not a process group and not a session, which is the obvious way and does not
# hold.** Measured in seat vince with Schlong through Faugus: the Faugus runner
# starts the game's script in a session of its own, bubblewrap makes another,
# and wineserver and each winedevice.exe one more each. Seven sessions for one
# game, and the only thing they share is that systemd put them all in the same
# cgroup. So the game gets a cgroup of its own, a transient scope, and stopping
# that scope reaches everything in it however it was started, whatever it called
# setsid on, and whoever it was reparented to.
#
# The scope is also no longer part of Sunshine's own unit, where detached
# commands landed before. A Sunshine that crashed and was restarted by systemd
# took every game in its cgroup down with it; now the game outlives it.
#
# Stop sends SIGTERM to everything in the scope and SIGKILL to what is left
# after ten seconds. It cannot end a process stuck inside a kernel driver, and
# nothing can: that is the NVIDIA hang of 2026-12-14, where only a restart
# helped. The timeout around it is so that Sunshine, which waits for this
# command, still answers the client.
#
# Started from the seat's own launcher a game does not come through here, and
# Steam's games are not started through here either: Steam runs them, not the
# command Sunshine starts, so the scope would hold nothing. Quitting a Steam game
# is Steam's.

: "${XDG_RUNTIME_DIR:=/run/user/$(id -u)}"
export XDG_RUNTIME_DIR

# What every scope this starts is called, followed by a unique tail.
prefix=polyseat-game-

# Whether the player's service manager can be asked for a scope. It always can
# when Sunshine is the caller, which is a user unit; the check is for the one
# case where it cannot, so that a game still starts rather than not at all.
manager() {
    [ -S "$XDG_RUNTIME_DIR/bus" ] && [ -S "$XDG_RUNTIME_DIR/systemd/private" ]
}

run() {
    if [ $# -eq 0 ]; then
        echo "polyseat-game: run needs a command" >&2
        exit 2
    fi

    # Without a manager the game starts as it always did, uncontained. Quitting
    # it in Moonlight then ends nothing, which is how it was before.
    manager || exec "$@"

    # --scope runs the command in this process once the scope exists, so it
    # keeps the environment Sunshine gave it (the framerate cap is in there) and
    # the folder Sunshine started it in. --collect lets a scope whose game
    # failed go away rather than sit there as a failed unit.
    exec systemd-run --user --scope --quiet --collect \
        --unit="$prefix$(date +%s%N)" \
        --description="polyseat: ${SUNSHINE_APP_NAME:-game}" \
        -p TimeoutStopSec=10s \
        -- "$@"
}

stop() {
    manager || return 0

    # Every scope this ever started, rather than the one of this stream, because
    # there is only ever one: Sunshine runs a single application at a time, and
    # a scope still here from an earlier start is a game that should not be.
    timeout 30 systemctl --user stop "$prefix*.scope" >/dev/null 2>&1

    return 0
}

case "$1" in
    run)
        shift
        run "$@"
        ;;
    stop) stop ;;
    *)
        echo "usage: polyseat-game run COMMAND [ARG...] | polyseat-game stop" >&2
        exit 2
        ;;
esac

exit 0
