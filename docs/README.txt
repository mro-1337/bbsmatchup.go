BBS MATCH UP @VERSION@
A match-three door game for bulletin board systems

WHAT IS IN THE BOX
  bbsmatchup (.exe)        The game. All graphics and sounds are built in.
  install-xtrn.ini         Lets Synchronet install the door for you.
  INSTALL-SYNCHRONET.txt   Setup for Synchronet.
  INSTALL-MYSTIC.txt       Setup for Mystic.
  WHATSNEW.txt             What changed in each version.
  SYNCTERM.txt             What your callers need for graphics, sound and mouse.

TRY IT FIRST
  bbsmatchup -local
  This plays in your own window in text mode. On Windows it needs
  Windows 10 or later; as a door, the game runs on Windows 7 and later.

THE GAME
  Swap two neighbouring pieces to line up three or more.
  There are 64 levels: eight kinds, repeated over eight harder rounds.

    1 Switchboard      Switch On         Light every square
    2 Sweet Shop       Big Order         Collect what is asked
    3 Glass Alley      Long Haul         Score before the swaps run out
    4 Launch Pad       Countdown         Beat the clock
    5 Low Tide         High Tide         Hold back the water
    6 Back Forty       Garden Gauntlet   Pull every weed
    7 Jam Session      Follow the Tune   Match icons in the order shown
    8 Sports Session   Beat the Sysop    Outscore the computer

  Marble Mode is an endless game with its own high score list.
  Each level has its own icons. A caller can also keep one set for every level.

GRAPHICS
  The game asks each caller's terminal what it can do and picks JPEG XL,
  sixel or plain ANSI. Nothing needs setting up. If the pictures do not show,
  the caller can press G on the title screen to try another mode.

MUSIC AND SOUND
  There is a menu theme, a looping track for each level type and one for
  Marble Mode, plus sound effects. All of it is 16-bit PCM audio (WAV), sent
  only to callers whose SyncTERM can play it. Everyone else plays in silence.
  Press M to turn music on or off and S for sound effects. The game remembers
  each caller's choice.
  Each track is under 1 MB and is sent once, then kept by SyncTERM.

UPGRADING FROM 1.0
  Replace the program and leave the "data" folder alone. Scores carry over.

SAVED GAMES AND SCORES
  Everything is kept in a folder called "data" beside the program:
    players.json   Each caller's progress and scores.
    scores.txt     The high scores as plain text.
    scores.ans     The high scores in colour, ready for a BBS bulletin.
  The program must be allowed to write there. Any number of nodes can play
  at once. Callers are known by their BBS handle. To back up, copy the folder.

OPTIONS
  bbsmatchup <DOOR32.SYS or its folder> [options]
    -local          Play here, without a BBS.
    -name NAME      Player name for -local.
    -stdio          Use standard input and output instead of the socket.
    -gfx MODE       auto, jxl, sixel or ansi. The default is auto.
    -utf8           Send UTF-8 text instead of CP437.
    -data FOLDER    Keep saved games somewhere else.
    -idle MINUTES   Send quiet callers back to the BBS. The default is 5.
    -scores         Print the high scores.
    -reset          Erase every saved game and score.
