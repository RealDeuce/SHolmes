# The Adventures of Sherlock Holmes

Go port of Michael W. Bayley's game, based on Stephen Hurd's OpenDoors
3.00 conversion distributed by BBSFiles.com. The 21 cases, screens, sample
case, time controls, configuration and original manuals are copied from
the 3.00 distribution. No original executable or DLL is required.

## Build and play

Use Go 1.26 or later with cgo and a native C compiler. The
[OpenDoors v6.4.0](https://github.com/RealDeuce/OpenDoors/tree/v6.4.0/go)
binding builds its own console sources. The first build needs access to
the module unless it is already cached.

From a fresh checkout, run the following commands. On FreeBSD the Go
command may be called `go126`.

```sh
go build -o sherlock .
go build -o timegen ./cmd/timegen
cp -n sherlock.cfg.example sherlock.cfg
./sherlock
```

Use an 80-column ANSI terminal. Choose N for plain text, I for IBM
monochrome or C for IBM color. Enter selects color. Choose a numbered
case and use `HELP`, `DHELP`, `MAP` and `CASE` for reference. Try
`GOTO GALLERY`, `PASS` if sealed, and `STATUS`. Return with
`GOTO 221B` before 11 PM to give Lestrade your answers. See
[sherlock.doc](sherlock.doc) for the original player's guide.

## BBS setup

Run one process per caller with this directory as the working directory.
Local play is unrated. Passing a node selects door mode. OpenDoors handles
the launcher, terminal, carrier, BBS time balance, inactivity and paging.

```sh
./sherlock
./sherlock 1
./sherlock 1 /path/to/node
./sherlock 1 /path/to/node/door.sys 3
./sherlock --node 1 --drop /path/to/node/door32.sys
```

The third positional argument is an inherited open serial or socket handle.
Use `./sherlock --help` for the binding's additional flags.

**Change the sample editor login and password before enabling BBS
access.** Git ignores your local `sherlock.cfg`. Keep its five lines in
this order.

1. BBS name
2. Player documentation path, retained for compatibility
3. Top-ten bulletin path
4. Editor login, matched without ASCII case distinctions
5. Editor password, case sensitive

Type `EDITOR` at case selection or during an investigation. The local
operator and the configured login can use it. Edits are saved on previous,
next or quit. The editor prompts for the password once per session.

The supplied `sherlock.tim` restricts BBS play by security level and time
of day. It requires at least level 6, with further restrictions during
daytime. Edit `times.def` and run `./timegen times.def sherlock.tim` to
change it. Omit the TIM file to use only the BBS limits. See
[sh.doc](sh.doc) for the control definitions and the case format.

## Files and migration

* Keep the case files, `sherlock.cfg`, and all three variants of each rules,
  map, help and detailed help screen together. Keep the original CP437
  bytes. Case files use the SHL extension. Up to 100 files are listed in
  filename order, 16 per page. The rating follows the case's ID tag.
* A new installation starts empty. To migrate, stop other writers and back
  up the old player file before copying it here. Daily startup maintenance
  removes records older than 30 days, including on a local launch.
  `sherlock.dat` is the 12-byte maintenance date. Unknown dates are retained
  for operator review. Truncated player files are rejected before rewriting.
* `sherlock.plr` keeps the original 174-byte records. The seven NUL-terminated
  fields start at offsets 0, 32, 36, 44, 50, 62 and 70. The 100 ASCII case
  flags start at 74. A new rated attempt counts even on quit, timeout or
  disconnect. Samples and replays leave the record unchanged.
* All Go nodes should use the same directory. They coordinate updates via
  `sherlock.lck`. The OS releases the lock on close. Leave that file in
  place. The old executable does not participate in this locking protocol.
  Use a filesystem that supports locking across all nodes. AIX and Solaris
  use POSIX record locks, other Unix targets use `flock`, and Windows opens
  the lock file exclusively.
* The game stages player, date and bulletin updates in the destination
  directory. Grant the door permission to create and rename files there.
  Windows retries a blocked rename for up to one second. A reader keeping
  the bulletin open longer can leave the previous bulletin in place even
  though the score was saved.
* For callers subject to wait controls, `sherlock.wait` stores same-day
  finish times because the legacy player record has no finish timestamp.
  Errors and editor access go to `sherlock.err`.
* The port uses elapsed seconds for daily usage, honors local-time access
  periods and supports a populated fourth question. It skips the empty
  fourth pair in case 13. Case 21 is the short case supplied with 3.00,
  including its empty location records.

## Verification

Run `go test ./...` and `go vet ./...` against the supplied data.
The tests play all 21 cases, exercise the editor and record formats, and
compare the compiler output with the distributed TIM. Tests in
`internal/gamefile` check locking between processes and file replacement
independently of cgo. Unix tests also run
real OpenDoors sessions over inherited sockets in temporary directories.
Use `go test -short ./...` to skip those native sessions.
