# jam

A rhythm game in Go for guitar, bass and drum controllers, in the spirit of Guitar Hero and Rock Band. It plays Clone Hero / YARG song folders (`notes.chart` or `notes.mid`, `song.ini`, audio stems) and records every input of every run so you can see exactly what happened afterwards.

Built on [Ebitengine](https://ebitengine.org). Windows first; Linux and macOS build from the same code.

## Status

Working now:

- Guitar, bass, rhythm, co-op and 5-lane keys: strums, HOPOs (natural and forced), taps, open notes, chords with anchoring, sustains (extended and disjoint), star power phrases with whammy charge and tilt/button activation, solos.
- Drums: 4-lane, pro (cymbals vs toms) and 5-lane, Expert+ double kick, fills as star power activation, accents and ghosts shown.
- Charts: `.chart` and `notes.mid` (including Phase Shift SysEx taps/opens, `[ENHANCED_OPENS]`, tom markers, chart dynamics), `song.ini` overrides (`delay`, `hopo_frequency`, `eighthnote_hopo`, `sustain_cutoff_threshold`, `multiplier_note`, `pro_drums`, `five_lane_drums`).
- Audio: every stem plays in sync; your instrument's stem drops out when you miss. Overstrums make a noise by default; Settings > Audio picks which mistakes do (none, overstrums, extra hits, every miss) and how loud.
- Song previews: the song list plays the selected song from `song.ini`'s `preview_start_time` (to `preview_end_time` if set, otherwise 30 s), from a `preview` audio file if the folder has one, or else from the first chorus or a spot partway in. Settings > Audio sets their volume or turns them off.
- Audio formats: `.ogg`, `.mp3`, `.wav` play natively; `.opus`, `.flac`, `.m4a`, `.aiff` go through ffmpeg (`winget install ffmpeg`).
- Input: XInput guitars are polled on their own ~1 kHz thread with high resolution timestamps (CRKD guitars present as Guitar Hero style Xbox 360 guitars and work with the defaults). MIDI drum kits are the default drum input, with General MIDI note defaults. Keyboard and other gamepads work too.
- Setup wizard per instrument: detects the device, then each fret, strum, Star Power, tilt, whammy, Start and Select (or each pad, collecting every note a pad sends, like head and rim). Live test screen with a raw event log, then save.
- Latency calibration: audio (tap to a click track) and video (tap to a visual metronome).
- Recording and analysis: every run is saved with all inputs and judgments. The results screen shows a timing histogram, early/late bias, accuracy per section, accuracy per note type, every miss with a reason ("wrong frets: held --Y--, needed -R---", "120 ms too late", "hit the tom, chart has a cymbal"), sustains held, streak breaks, and tips. Runs re-simulate exactly from their inputs.
- Run visuals and history: more results pages draw the run (timing of every hit across the song with misses, overstrums and the streak; the whole chart with each note marked hit or missed; misses per fret (or pad) per section; a section report card) and the player's history on that part (score, hit % and streak per attempt; sections across attempts; notes you keep missing or have fixed; timing per attempt). F (or the button, or Settings > Display > Results charts) draws them across the whole window, including the sides of an ultrawide one; B (or the button) writes the same as one HTML page and opens it in the browser, where Wide view does the same.
- Appearance: Settings > Appearance picks a theme (Jam, Neon, Arcade, Chrome, Pastel, Midnight, Gold, Glass, Color-blind friendly), a note material (classic, glossy, matte, metal, glass, neon, flat), rim, note size and highway style, and edits every color one by one (hue, saturation, brightness, quick picks or a hex code) while a song plays in a live preview. Changes make a custom look, which can be saved as a theme file to keep or share.
- Clock: the local time of day sits in the bottom right corner of every screen (of the window, on wider screens), in the current theme's colors.
- Lyrics: karaoke-style lines from `.chart` lyrics, `PART VOCALS` and `HARM1`-`HARM3`, or any number of vocal parts from a `chart.jam.json` project file next to the chart. Backing parts show below or above the lead, each in its own color. Charts can animate lyrics (see Lyric effects below); Settings > Highway and visuals > Lyric effects picks Full, Calm or Off.
- Local multiplayer: up to 8 players, each on their own highway, in one row or two rows of four (see Multiplayer below). Band, head to head and party modes.
- Profiles: every player has a name and color, their own gameplay settings, highway, calibration, controller setup, best scores and run history. Main menu > Profiles switches who's playing, makes, renames, recolors and deletes them.
- Clone Hero song folders are imported automatically from Clone Hero's `settings.ini` on first run. A built-in demo song is always available.

Planned: online play, custom art (highway and gem images), singing with a microphone, `.sng` packages, auto-charting from audio.

## Build

Requires Go 1.24+.

```sh
# Windows exe (no cgo needed), from Windows, WSL or Linux:
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w" -o jam.exe ./cmd/jam

# Linux needs the usual Ebitengine packages:
#   libgl1-mesa-dev libxcursor-dev libxi-dev libxinerama-dev libxrandr-dev libxxf86vm-dev libasound2-dev
go build ./cmd/jam

go test ./...
```

## Play

```
jam                                   start the game
jam --song <folder> [--instrument drums] [--difficulty hard] [--autoplay]
jam --song <folder> --players 4 [--mode band|h2h|party] [--layout auto|row|rows] [--autoplay]
```

After a song, green goes back to the song list and yellow (or Tab) plays it again. Menus work from the keyboard (arrows, Enter, Esc), a guitar (strum to move, green to select, red to go back) or a drum kit (yellow up, blue down, green select, red back). F11 toggles fullscreen. Start or Esc pauses a song. Coming out of pause runs the count-in with the song held still, and Start or Esc during it pauses again.

On a guitar in the song list, tap yellow for the options, or hold yellow for shortcuts: green random, red next sort, blue filters, orange search, strum down reverses the order, strum up changes the difficulty scale. Text boxes open an on-screen keyboard when a controller was the last thing used: strum, blue/orange or the d-pad move, green presses, red deletes, yellow is a space, Start is done.

Default guitar keys if you play on a keyboard: A S D F G for frets, Up/Down arrows to strum, Space for Star Power.

## Multiplayer

Main menu > Multiplayer opens the lobby. Anyone joins by pressing Start or green on a guitar, green on a drum kit, or Enter on the keyboard; that controller is theirs until they leave. Each player sets up their own card with their own controller: profile (or a new one), instrument and difficulty, then Ready. Red leaves (or un-readies). The first player also picks the mode and layout.

- **Band**: one band score. A player whose rock meter runs out (with No fail off in their profile) is out until a bandmate activates star power, which brings them back at half rock. The song fails only if everyone is out at once.
- **Head to head**: everyone for themselves, ranked live on each highway and in the results. A player who fails stops; the song ends when everyone has.
- **Party**: songs play back to back with no failing. Songs come from the playlist being built (in order), then at random from the library, preferring songs with everyone's parts. Anyone can join mid-song by pressing Start on a free controller: they set up on a card in a new highway while the music keeps going, and their notes start 2.5 s later. Start on your own controller opens your menu (switch instrument or difficulty, vote to skip the song, or leave the party) without pausing anyone else. A skip vote shows on everyone's highway; Start votes yes, and the song skips once more than half the players agree (15 s to get there, then 10 s before another vote). Scores show for a few seconds between songs while the next one loads. Esc pauses (skip a song, or back to the lobby).

Layouts: Auto (up to 4 side by side, 5 to 8 in two rows of four), One row, or Two rows. Players pick from the parts their controller plays: a guitar any 5-fret part (guitar, bass, rhythm, keys, co-op), a drum kit drums, the keyboard anything. In band and head to head, the song list's picker shows each player's part for that song (left/right changes the instrument, green the difficulty); a player whose instrument the song doesn't have sits out. Any player's Start (or Esc) pauses. Results show every player's card; green opens one player's full analysis.

Controller mappings belong to profiles. Settings > Controls shows a player's current bindings, starting on whoever owns the controller that pressed green (a controller belongs to the profile that last joined with it or set it up; the keyboard belongs to no one). Green on a row rebinds just that control, and yellow adds another, removes one or goes back to the default; a control already in use swaps with what had it. Any button can be assigned, d-pad included, and Menus has its own rows. The full setup is a row at the bottom. A player's lobby card has Controls for their own controller, and Profiles has guitar and drum setup for each profile. Joining on a controller brings back the profile it belongs to.

Every player's run is recorded under their profile. Band saves are part of the recording, so runs still re-simulate exactly. `jam --song <folder> --players 4 --autoplay [--mode h2h] [--layout rows]` plays a song with bots on every part (for trying layouts).

## Chart editor

Press F8 on the song list (or Options > Edit chart) to chart the highlighted song's part. The editor plays the song and writes its work to `chart.jam.json` in the song folder. The original `.chart` or `.mid` is never changed, and `Esc` discards unsaved work.

- **Parts**: I moves to the next instrument and D to the next difficulty, so you can add a part the chart doesn't have yet (say a bass part to a guitar-only chart). Each part keeps its unsaved notes until you save, and Ctrl+S saves them all.
- **Notes** (guitar-style parts and drums): Space plays and pauses. While the song plays, press 1-5 on the beat to add notes to the lanes (G R Y B O). Stopped, the arrows move the cursor, 1-5 toggle a lane on the cursor row, `L` cycles the sustain (none, 1, 2 or 4 beats), Delete removes the note, and `[` `]` change the grid (beat down to 1/16). The notes view is drawn on the game's own highway, so you see the part as it plays. Star power, solo and drum fill phrases come from the chart until you change them.
- **Mouse** (notes view): click a lane to put a note on the row under the pointer (a marker shows where it will go). Drag up from a new note for a sustain. Click an existing note, or right click it, to take that lane off. On drums the kick is the bar left of the lanes, Shift+click toggles a cymbal and Ctrl+click cycles accent and ghost. The wheel moves the cursor a step, Shift+wheel a beat. Clicking doesn't move the cursor, so the view stays put while you work.
- **Waveform**: the song's loudness is drawn down the highway (decoded in the background when the editor opens, so it appears a moment after). `W` shows or hides it.
- **Drums**: the pads (1-6: kick, red, yellow, blue, green or orange, and green on a five-lane kit) toggle a note on the cursor row. Ctrl with a pad key cycles accent, ghost and plain; Shift+yellow, blue or green marks a cymbal on a pro kit; X makes the kick a double kick; M cycles the kit between four-lane, pro and five-lane.
- **Controller**: while you're in notes mode, the guitar's frets and drum pads work like the number keys: a press toggles that lane at the cursor, so you can play along while the song runs. A strum (strum up or down) makes a note from the frets held at that moment, or an open note if none are held. A fret pressed and let go without a strum is a tap; a fret held down is a sustain as long as it was held, and a fret held through a strum sustains that note. Star Power (Back) steps the note at the cursor through tap, hopo and strum. Keyboard guitar keys (A, S, ...) don't edit the chart, because S is the sync key.
- **Lyrics** (Tab switches): Ctrl+V pastes the clipboard as lyrics (a line per phrase, a word per syllable), then play the song and tap the tap key (Enter by default; Ctrl+K sets another key) on each word as it's sung. Space ends a word and starts the next one; Ctrl+Space plays and pauses. While the song plays, press Enter as each word is sung; the word is timed where the song is, and the next word is selected. Stopped, Enter just moves on. Type to write the selected word (a hyphen at the end joins it to the next word), Ins adds a word, Ctrl+Enter starts a new line, Ctrl+Backspace joins a line to the next. Effects already in the file stay as written.
- **Phrases and sections** (notes mode): `P` marks star power, `O` a solo and, on drums, `F` a fill. Press the key on the first note, move to the last note and press it again (Esc cancels). Pressing it inside an existing phrase removes that phrase. `N` names a section at the cursor (Enter keeps it, Esc cancels) and Shift+N removes the nearest one. Phrases are saved with the part and sections with the chart, in `chart.jam.json`.
- **Sync points** (notes mode): while the song plays, press S on a beat to pin that beat to the song's current time; Shift+S removes the nearest one. Between points the tempo follows them, so notes and lyrics stay on the music when the tempo drifts. The readout shows the tempo at the cursor.
- **Timing**: the playhead and stamps use the audio offset (Settings, or Calibrate latency), the same way the game judges input.
- **Save**: Ctrl+S (Cmd+S on a Mac).

## Command line tools

```
jam analyze [run file] [--window 90]  print a run's analysis; --window re-simulates with a different hit window
jam analyze --html [--open] [--out f] [--everyone] [run file]
                                     also write the visual report (with the player's history; --everyone: all players')
jam probe [seconds]                   print raw XInput and MIDI events with timestamps (no window)
jam check [folder...]                 parse every chart in your library and run each track through the engine
jam demo [folder]                     write the demo song
```

## Lyric effects

Charts made for jam can animate their lyrics. Effects go inline in any lyric, and a tag can open in one syllable and close in a later one:

```
lyric <fx=shake:2>BURN      lyric IT      lyric DOWN</fx>
lyric <fx=color:#ff4d6d,glow>red</fx>
```

In `chart.jam.json` they also go in `fx` lists on a syllable, a phrase or a whole vocal part (`"fx": ["wave", "zoom:2"]`); a syllable's own list wins over its phrase's, which wins over its part's. Other games don't know these tags, so keep them to charts meant for jam.

| Effect | What it does |
|---|---|
| `color:#hex` | sung color for the syllable |
| `rainbow` | hue drifts across the sung letters |
| `glow[:size]` | halo around sung letters |
| `whisper` | smaller, italic, faded |
| `pulse` | the line breathes on the beat |
| `bounce` | each syllable hops as it's sung |
| `wave[:height]` | letters ride a slow wave |
| `shake[:n]` | letters jitter while sung |
| `zoom[:scale]` | the syllable pops big on its hit |
| `hold` | a held syllable's letters spread over the note |
| `glitch` | color channels split while sung |
| `type` | letters appear only as they're sung |
| `flyin` | letters drop into place before the phrase |
| `explode` | the syllable bursts into sparks after it's sung |
| `takeover` | the phrase fills the middle of the screen |

Calm leaves out shake, glitch, explode, wave, fly in and takeover.

## Where things live

Under `%AppData%\jam` on Windows (`~/.config/jam` on Linux; override with `JAM_HOME`):

- `settings.json`: library folders, multiplayer mode and layout, and the active profile's calibration, hit windows and highway shape
- `bindings.json`: the first profile's controller mappings per instrument family (guitar, drums)
- `scores.json`: the first profile's best scores
- `profiles/`: one `<id>.json` per profile (name, color, gameplay settings, highway, calibration), plus `<id>.bindings.json` and `<id>.scores.json` for every profile after the first
- `runs/`: one gzipped JSON file per playthrough with every input and judgment
- `songs/`: the demo song (and a good place for your own)
- `chart.jam.json` (in a song folder): the chart editor's work: authored notes per part and difficulty (`tracks`), lyrics (`vocals`), the tempo grid (`grid`), sync points (`sync`) and practice sections (`sections`). Each part in `tracks` can carry its own star power, solo and fill phrases (`phrases`). Ticks are the chart's own. Written by the editor and read by the game; the game ignores sections it doesn't know
- `themes/`: theme files, one JSON file per theme (`name`, `colors` by slot as `#RRGGBB`, `material`, `rim`, `highway`, `highway_opacity`, `beat_lines`, `lane_lines`; anything left out comes from the Jam theme)

## Layout

```
cmd/jam            entry point and CLI tools
internal/chart     .chart / .mid / song.ini loaders, tempo map, song folders
internal/engine    deterministic gameplay rules (guitar, drums), scoring, star power
internal/input     XInput poller, MIDI (Windows, Linux), keyboard/gamepads, bindings, mapper
internal/playback  stem loading and sync, ffmpeg decoding, synthesized sound effects
internal/replay    run recording, re-simulation and analysis
internal/render    highway, gems, HUD, fonts
internal/profile   player profiles
internal/app       scenes: menus, song select, play, results, wizard, calibration, settings, lobby, multiplayer, profiles
internal/demo      built-in demo song
```

The engine is a discrete-event simulation: given a chart, settings and a list of timestamped inputs it always produces the same judgments, no matter how often it is advanced. The game keeps it about 40 ms behind real time so inputs that arrive a frame late are still processed in order.

## Credits

Fonts: Barlow and Barlow Condensed by The Barlow Project Authors, SIL Open Font License 1.1 (`internal/render/fonts/OFL.txt`). Chart format details follow the community documentation at [TheNathannator/GuitarGame_ChartFormats](https://github.com/TheNathannator/GuitarGame_ChartFormats).
