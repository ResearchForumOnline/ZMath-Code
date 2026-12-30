# Creative projects

Download version 0.1.17 or build the compiler from this source tree with Go 1.24 or later and the dependencies in go.mod. On Windows use `go build -trimpath -o zmath.exe .` in the root. Run `go test -count=1 .` to exercise the starter, preview and bundle paths. On other systems use the locally built binary with a matching name. Only the Windows run has been checked interactively.

The defaults are in [examples/creative](../examples/creative). The compiler automatically includes the authored inputs. Each new project generates a fresh script from its .zm module. Run `zmath help projects` for an overview.

## Edit in Studio

Run `zmath studio` and choose Orbit, Aster Run, Quarta or Geometry. You can also
describe a project, for example “make a 3D racing game”. Studio selects a
starter locally. Use **Check** to find errors and **Run** to preview your edits.
For [Aster Run](../examples/racer/README.md) choose **Drive** to steer, pause and
replay your controls. A C17 compiler is only needed to build the native game.

- **Save draft** keeps every editor file for this project in one local JSON file. Incomplete code is fine. Use **Open draft** to restore a file up to 8 MiB. Review the source before running it.
- **Save HTML** creates a standalone page for Orbit, Quarta or Geometry. In the Quarta preview, use **Export model** to download an OBJ or binary STL mesh.
- **Save project** creates an editable ZIP with built-in support files. Extract it and use `zmath serve MyFolder` to reopen the folder.
- **Save .zm only** exports just the source files, even if they do not compile yet. Copy those files back into a project with custom artwork or scripts and regenerate any derived files. Studio never overwrites the original directory.

Studio uses built-in support files for previews and ZIPs, including when you open
an existing folder. To preview your own local HTML, CSS and JavaScript, inspect
the files first and then use `zmath play MyFolder`. The browser-only playground
keeps the three lightweight Website, App and AI chip starters.

## First edits

**A faster game.** In `orbit.zm` change `let speed = 8 + next // 6` to `let speed = 8 + next // 4`. Later gates now come faster. The 60 Hz tick is independent of the screen refresh rate. Tap Space once per switch, use the arrow keys to choose a track, P to pause and R to restart. All 32 original routes have winning input sequences. Test your changes before assuming they preserve difficulty. The original game uses a 60-bit state, so use the BigInt `zmathCall` interface for the state. A regular JavaScript number cannot store every bit.

**A wider vase neck.** In `quarta.zm` find the two occurrences of `6150` defining the Arc profile. Change both to `7300` to widen the transition and keep the adjoining curve continuous. Save and reload. Drag to orbit. Select **Mesh** to inspect the grid or **Export model** to save binary STL or Wavefront OBJ. These files use millimetres, Z up. The glaze is for preview. The wall control sets a radial inset. Perpendicular thickness can vary. Check scale and thickness in your slicer before printing. No physical test was made.

**A fast projectile.** In Crossing, try Pass through, Land inside, Go around and Graze. The endpoint can be outside the block even when the entire path hits. Use `geo_segment_box` for the step and `geo_entry` for the first point of contact. Reverse the segment to obtain the exit. Coordinates use 256 ticks per unit. The separate `geo_sphere_box` function checks a sphere at one instant. See the [geometry reference](../examples/creative/geometry/README.md) for ranges, camera direction and examples.

## Command line

Run the locally built compiler in PowerShell from the compiler directory.

```powershell
.\zmath.exe version
.\zmath.exe new game MyRun
.\zmath.exe new design MyVase
.\zmath.exe new geometry MyScene
.\zmath.exe run MyRun\orbit.zm
.\zmath.exe run MyVase\quarta.zm
.\zmath.exe call MyScene\geometry.zm geo_scale
.\zmath.exe play MyVase
.\zmath.exe bundle MyVase -o Vase-01.html
```

The three sample checks return 1, 63000 and 256. Stop the preview before issuing the next command in that same terminal. Use `--no-open` after the folder if you prefer to open the local link manually. Each output path must be new. For the game, model or geometry projects use `play` for the live build. The older `serve` and `preview` interfaces have different project formats.

## Project format

The `play.json` file lists flat input names. A project can contain several modules and styles. A new ZMath source named `ship.zm` should be listed in the manifest. Refer to its generated `ship.js` in the HTML. Only the source belongs in the manifest. The compiler re-creates the script each time, even if a previous snapshot exists.

```json
["ship.zm", "game.css", "controls.js"]
```

Use exactly these tag forms in index.html. Put scripts after their target elements, ordered by dependency. Use a modern browser with BigInt. The global for `ship.zm` is `ZMath_ship`.

```html
<link rel="stylesheet" href="game.css">
<script src="ship.js"></script>
<script src="controls.js"></script>
```

The bundle command handles plain classic scripts and CSS in this convention. It does not rewrite module imports, images, font links, URLs inside CSS or network calls. Keep intended offline assets inline. Use at most 24 named inputs, 1 MiB per input, a 4 KiB manifest and a 4 MiB page. Names use ASCII letters, digits, underscores and an optional hyphen for CSS and plain JS files. Start with a letter or underscore. The browser host supports pure signed integer functions and read-only integer vectors. Native floating-point and device operations use other compiler backends.

The preview serves a single compiled page at a random local loopback path. No directory listing or file-writing endpoint is provided. A sandbox limits storage and outside requests, so the best score may reset on reload. A separately opened offline page can store its best score if the browser permits it. Treat any exported HTML with scripts as executable content.
