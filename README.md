# BBS Match Up

![Title screen](docs/images/title.png)

**A match-three door game for bulletin board systems.** Swap neighbouring
pieces, line up three or more, and set off chain reactions. Every level has its
own icons, its own music and its own way to win.

It is an original game with its own art, levels and soundtrack, written in Go.
It runs as a single program on Windows and Linux, with everything built in.

## What you get

- **64 levels:** eight kinds, repeated over eight rounds that get harder
- **Marble Mode:** an endless game with its own high score list
- **Three kinds of graphics:** JPEG XL, sixel or ANSI, picked to suit each caller
- **Music and sound effects:** ten original tracks, with separate on/off switches
- **Mouse or keyboard:** click, drag, or use the arrow keys
- **Shared high scores:** one list for every node, by BBS handle

## The levels

![Level list](docs/images/level-list.png)

| | Level | Mode | How to win |
|---|---|---|---|
| 1 | Switchboard | Switch On | Matches light the squares under them. Light all 56 before your moves run out. |
| 2 | Sweet Shop | Big Order | Collect the three candies on the order before your moves run out. |
| 3 | Glass Alley | Long Haul | Reach the goal score before the board has no swaps left. No power pieces. |
| 4 | Launch Pad | Countdown | Reach the goal score in 90 seconds. Matching four or more adds 3 seconds. |
| 5 | Low Tide | High Tide | The water keeps rising. Match in its top row to push it down, and hold out until your moves are up. |
| 6 | Back Forty | Garden Gauntlet | Match beside a weed to pull it. Pull none on a turn and another one sprouts. |
| 7 | Jam Session | Follow the Tune | Match the icons in the order shown. Matches in tune score triple. |
| 8 | Sports Session | Beat the Sysop | Take turns with the computer. Match four or more to go again. Most points after ten rounds wins. |

After level 8 the cycle starts again with tougher goals. Clearing a level opens
the next one and earns one to three diamonds, depending on how well you did.

| | |
|---|---|
| ![Sweet Shop](docs/images/sweet-shop.png) | ![Launch Pad](docs/images/launch-pad.png) |
| ![Low Tide](docs/images/low-tide.png) | ![Back Forty](docs/images/back-forty.png) |
| ![Jam Session](docs/images/jam-session.png) | ![Sports Session](docs/images/sports-session.png) |

## Marble Mode

![Marble Mode](docs/images/marble-mode.png)

No goals, no move limit and no power pieces. Every swap has to make a match,
and the game ends when none are left.

## Power pieces

Bigger matches leave something useful behind. Each icon set has its own names
and pictures for them, but they always work the same way.

| Match | You get | What it does |
|---|---|---|
| Four in a line | Line piece | Clears its whole row or column when it is matched |
| An L or T shape | Burst piece | Swap it with any neighbour to clear a 3x3 block |
| Five in a line | Wild piece | Swap it with an icon to clear every one of that kind |

Swap two power pieces together for something bigger.

## Scoring

- Each piece you clear is worth 10 points. Matches of four or more, and power
  pieces, add extra.
- When falling pieces make another match, that step is worth double, then
  triple, and so on.
- Winning with moves or time to spare earns a bonus.
- Your Levels score is your best score on each level, added together.

![High scores](docs/images/high-scores.png)

## Controls

| Key | Mouse | Action |
|---|---|---|
| Arrows | | Move around the board |
| Space, then an arrow | Click two neighbours, or drag | Swap two pieces |
| H | Click it | Show a hint |
| I | Click it | Change the icon set |
| S / M | Click it | Sound effects / music on or off |
| G (title screen) | Click it | Switch graphics mode |
| Esc | Right-click | Cancel or go back |
| Q | Click it | Quit |

There are eight icon sets: Tech, Candy, Marbles, Space, Ocean, Garden, Music and
Sports. Each level normally uses its own, or a caller can keep a favourite for
every level.

## What callers need

| Terminal | Graphics | Sound |
|---|---|---|
| SyncTERM 1.10 or later | JPEG XL | Music and effects |
| SyncTERM 1.4 to 1.9 | JPEG XL | None |
| GoTerm | JPEG XL | Music and effects |
| Other sixel terminals | Sixel | None |
| Anything else | ANSI | None |

Use an 80x25 screen. If clicks do nothing in SyncTERM, press Alt+O. There is
more in [docs/SYNCTERM.txt](docs/SYNCTERM.txt).

## Installing

The game uses `DOOR32.SYS`. Unpack it into its own folder, then follow the guide
for your BBS.

**[Synchronet](docs/INSTALL-SYNCHRONET.txt):** put it in `xtrn/bbsmatchup`, then
run this from the `exec` folder:

    jsexec install-xtrn ../xtrn/bbsmatchup

**[Mystic](docs/INSTALL-MYSTIC.txt):** add a menu item with command `D3` and the
path to the program followed by `%P`:

    C:\mystic\doors\bbsmatchup\bbsmatchup.exe %P

**Just looking?** Run `bbsmatchup -local` to play in your own window in text
mode.

Saved games and scores live in a `data` folder beside the program. To upgrade,
replace the program and leave that folder alone. The game also writes
`scores.ans` and `scores.txt` there, ready to use as bulletins.

### Options

| Option | What it does |
|---|---|
| `-local` | Play here, without a BBS |
| `-stdio` | Use standard input and output instead of the socket |
| `-gfx MODE` | `auto`, `jxl`, `sixel` or `ansi` |
| `-data FOLDER` | Keep saved games somewhere else |
| `-idle MINUTES` | Send quiet callers back to the BBS (normally 5) |
| `-scores` | Print the high scores |
| `-reset` | Erase every saved game and score |
| `-version` | Show the version |

## Building it yourself

You need Go 1.20 or later. Programs built with 1.20 run on Windows 7 and later.
Newer versions of Go need Windows 10.

    go build                            # for this computer
    GOOS=windows GOARCH=386 go build    # for 32-bit Windows
    tools/release.sh /path/to/output    # every download at once

`go test -v` checks the rules and plays thousands of simulated games to measure
how hard each level is. The scripts that make the art and music are in `tools`.

## More

- [What changed in each version](docs/WHATSNEW.txt)
- [Third-party material](NOTICE.md)
