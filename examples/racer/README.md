# Aster Run

Fly a twin-engine skimmer through a chain of crystal islands. Collect the mint diamonds and avoid the red striped barricades. Finish 48 gates with at least one shield. A perfect run is worth 5,490 points.

[Build your own game](MAKING-GAMES.md) shows how to turn this starter into a 48-second collection game with two edits.

## Edit in desktop Studio

Start `zmath studio` and choose **Aster Run**. Use the file selector to edit
any of the six ZMath files. **Check** validates the complete program and its
host ports. **Preview frame** replays ticks 0 to 4,100 on any of the 32
courses. Pick **Overhead** for the second camera. The native executable adds
the optional spiral glow effect.

Choose **Drive** to start at the first gate. Hold the left or right arrow,
A or D, or an on-screen steering button. Press Escape or **Pause** to stop.
Scrub the tick field to inspect any recorded position. Return to the last
tick to continue driving. **Replay** plays back the same controls with the
current code, so a change to the rules can change the outcome. **Demo**
clears the recording and returns to the built-in pilot.

The simulation uses 60 ticks per second of game time. The preview requests
up to ten images per second, with at most eight new ticks per image. A busy
computer can slow playback. The native game runs its own display loop.

**Save draft + flight** keeps all six sources, course, starting camera,
selected tick and controls together in a local JSON file. Use **Open draft**
to review a saved run. The draft is the only export that includes controls.
**Save project** creates a ZIP with the source and stock support files.
Extract it and run `zmath serve MyFolder` on the project folder. When working
with custom assets, use **Save .zm only** and copy those files into your
own project before rebuilding.

To enable **Build native game**, start Studio with
`zmath studio --cc ABSOLUTE-PATH-TO-TRUSTED-COMPILER`. Studio asks before
compiling. It uses the built-in adapter and downloads the result without
running it. On Linux and macOS, set the executable bit on your download
and use the replay commands. Only build source you trust.

## Build and play

Use ZMath Code 0.1.17 or newer. The standalone Windows game runs offline without a browser, JavaScript or a separate compiler.

```powershell
zmath new racer MyFlight
zmath native-game MyFlight --check
zmath native-game MyFlight -o Aster.exe
.\Aster.exe
```

If this folder already exists, start with the check from its parent. Pick a fresh output name for each build. Run the compiler by its absolute path if you have an earlier version installed. Compiling the game requires a trusted C17 compiler. The CLI looks for Zig, cc, Clang and GCC in that order. On Windows use Zig or a MinGW-compatible compiler with Win32 and GDI libraries. Pass `--cc` followed by the absolute compiler path after the output file to choose one. The first build can take several minutes while the compiler prepares its runtime. The build command stops after twelve minutes. The project check only needs ZMath. Linux and macOS builds provide the headless commands below. The interactive window uses Windows.

| Action | Key |
| --- | --- |
| Start, pause or resume | Space |
| Change one lane | Left or Right, A or D |
| Travel across two lanes | Hold a direction |
| Switch between the perspective and overhead cameras | Tab |
| Restart this course | R |
| Try a different course after a crash or finish | Space |
| Exit | Escape |

Losing focus pauses an active race. High scores stay in memory for this process. Every missed diamond or collision breaks the pickup chain. Each clean pass of a barricade earns 10 points. The first pickup earns 100, then 20 more per consecutive pickup up to 200. Each shield left at the finish earns 250 points.

## Try a change

- In `game.zm`, lower the starting speed of 12 in `g_forward` and `g_start` to 10. The movement rules stay at 60 ticks a second.
- In `world.zm`, change the first wave amplitude in `w_path` to alter the bends. The road and all contacts share this function. The diamond is an octahedron with perspective-projected vertices and back-face culling.
- In `hud.zm`, adjust plaque colours or move the indicators. The glyphs and icons use the same triangle and span drawing functions as the world.
- The shared drawing functions in `canvas.zm` work in both views. Change `overhead.zm` to edit the second camera. The driver in `engine.zm` exposes state and framebuffer ports. Edit `demo_input` to create a different deterministic replay. This pilot is disabled in the normal window.

Run `native-game MyFlight --check` using the local `zmath` command and rebuild after edits. A successful source check verifies compilation and host signatures. The executable's `--check` exercises game behavior. Changing the game's rules may change the expected results.

## Verify and export

```powershell
.\Aster.exe --check
.\Aster.exe --window-check
.\Aster.exe --frame Title.ppm
.\Aster.exe --frame Flight.ppm 1500 3
.\Aster.exe --single --frame Reference.ppm 1500 3
.\Aster.exe --top --frame Overhead.ppm 1500 3
```

`--check` exercises all 32 seeded layouts, retries, loss of focus, collisions and wins. It compares a two-band render with a separately partitioned reference, pixel by pixel. The Windows-only `--window-check` uses a hidden window and memory drawing surface without taking focus. `--frame` writes a new binary RGB PPM at 640 × 360. Supply a replay tick from 0 to 4100 and a seed from 0 to 31. Tick 0 shows the title. Tick 1 starts the race. The optional leading `--single` draws the full frame on one thread. The `--top` switch selects the overhead camera at startup.

## Spiral lighting

Run Aster.exe with the optional --glow flag to add a four-arm halo to bright surfaces. Combine --glow with --frame or --top. The colour pass preserves the raw scene underneath, so covering a bright tile removes its old light. The game still uses the same rules. A glow-enabled --check compares every pixel with a full calculation across changing frames. This effect costs extra work over the unlit view.

The kernel gathers 32 offsets in eight quarter-turn groups with a 5 by 5 box at each offset. The ZMath Code compiler includes fixed offset and tile-support tables. Create a separate project with zmath new schedule to inspect the ZMath spiral and try the V14 controller. The controller is an offline example. The game uses the fixed row split described below.

## Engine contract

Each frame reads a 64-element signed integer state. The driver copies the previous state before `advance_game` writes the next one through the checked `put:i64` port. Each tick spans 1/60 second. A single delayed refresh can advance up to eight ticks. Crossing tests interpolate the lateral position at the contact plane.

The renderer follows the player with a 232-pixel focal length and an eye height of 750 world units. Scanlines map back to the curved road. Projected objects use the same geometry, with the farthest painted first. The scene and HUD draw in independent row bands. Windows uses one additional worker when available. In `engine.zm`, `row_split` selects row 165 for the perspective view and row 180 for the overhead view. The host requires a value from 1 through 359. Try `--single` for a comparison on your own PC. A bounded `span(y, left, right, colour)` writes packed RGB to a half-open interval, clips x to the image and rejects writes beyond the active band.

The CLI reads six files in order, `engine.zm`, `game.zm`, `canvas.zm`, `world.zm`, `overhead.zm`, `hud.zm`. It prints each starting line so combined diagnostics can be mapped back to the source. It emits a checked C header and compiles its built-in adapter in a temporary directory. It ignores project-side C sources, scripts and prebuilt headers. Only build projects and run compilers you trust. The adapter handles the wall clock, input events, worker scheduling, buffer writes, display and optional frame export. The Windows version uses the existing Win32 and GDI services. It needs no model or network access.

## What names the window?

Windows builds use the executable filename for the title bar. `Aster.exe` shows Aster Run. `Catch.exe` shows Catch. Both include the ZMath Code name. Rename your own build while it is closed to change the caption. This leaves the artwork drawn in `hud.zm` alone. The host keeps up to 80 UTF-16 units of the name, strips the file extension and replaces control characters. The folder path stays private. Use `--caption-check` on a newly built executable to print its actual hidden window title in UTF-8.
