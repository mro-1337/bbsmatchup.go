# BBS Match Up

A match-three door game for bulletin board systems, written in Go. It has its
own art, levels and music, and runs on Windows (32-bit and 64-bit) and Linux.

- **64 levels** in eight kinds, each with its own icons, music and way to win
- **Marble Mode**, an endless game with its own high score list
- **JPEG XL, sixel or ANSI graphics**, chosen for each caller's terminal
- **Music and sound effects** as PCM audio, in terminals that support them
- **Mouse and keyboard** control
- **High scores** shared by all nodes, plus ready-made score bulletins

## Setting it up

The game is one program with everything built in. It reads `DOOR32.SYS`.

- [Synchronet](docs/INSTALL-SYNCHRONET.txt)
- [Mystic](docs/INSTALL-MYSTIC.txt)
- [What callers need in SyncTERM and GoTerm](docs/SYNCTERM.txt)
- [What changed in each version](docs/WHATSNEW.txt)

To try it without a BBS, run `bbsmatchup -local`.

## Building

You need Go 1.20 or later. Go 1.20 is the last version whose programs run on
Windows 7 and 8.

    go build                                    # for this computer
    GOOS=windows GOARCH=386 go build            # for 32-bit Windows
    tools/release.sh /path/to/output            # every download

`go test -v` also plays thousands of simulated games to check the difficulty.

The finished pictures and sounds are in `assets`. The Python scripts that make
them are in `tools`: `build_assets.py` and `build_audio.py`.

See [NOTICE.md](NOTICE.md) for third-party material.
