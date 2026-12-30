# ZMath Code 0.1.17

## Edit a game and replay the same flight

Run `zmath studio` and select **Aster Run**. Choose **Drive**, steer with the arrow keys or the on-screen buttons and press Escape to pause. Select **Save draft + flight** to keep all six sources, the course, the camera and up to 4,100 ticks of controls in one local file.

Try changing a rule in `game.zm` and pressing **Replay**. The controls stay the same, so you can see what your edit changes. The preview runs in the ZMath VM. It reuses the compiled program while the six files stay unchanged and resumes from a matching simulation state.

A trusted C17 compiler is optional for the preview. To enable native export, start `zmath studio --cc ABSOLUTE_PATH`. Studio asks before building and downloads the result without running it. The native game window runs on Windows. Linux and macOS support headless checks and frame export.

## Keep your work

- **Check** validates project sources together and points to the file and line for compiler errors.
- **Save draft** keeps unfinished code. Opening a draft lets you review the source before you run it.
- **Save .zm only** exports the editor files while leaving custom assets alone. **Save project** creates a ZIP using the built-in support files. Repeated saves of the same project produce identical ZIPs.
- `zmath serve MyFolder` can recognize earlier exported project folders from a complete, unambiguous starter layout.
- **Save HTML** creates a standalone page for Orbit, Quarta or Geometry. Export Quarta models from the preview as OBJ or binary STL.
- **Public V14 files** use less memory when you run `zmath encode` or `zmath decode`. The decoder reads a bounded block at a time and checks the entire file before opening a new destination. Existing `.z14` files stay compatible. The original input limit remains 8 MiB.

Studio also recognizes V14 inference, BF16 matrix views, Win32 drawing, audio, rendering and scheduling starters. The browser-only playground keeps its three lightweight starters.

[Creative project guide](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.17/docs/CREATIVE.md) · [Aster Run controls and native builds](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.17/examples/racer/README.md)

Choose the archive matching your CPU. On Windows x64 use `zmath run`. The VS Code extension is a separate download. Check portable downloads against `SHA256SUMS.txt`. The portable binaries are unsigned.
