# ZMath Code 0.1.15

[Download for Windows, Linux or macOS](https://github.com/ResearchForumOnline/ZMath-Code/releases/tag/v0.1.15) and try the [creative projects guide](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.15/docs/CREATIVE.md).

## Make a game or a 3D model

```text
zmath new game MyRun
zmath play MyRun
```

Press Space to start Orbit Spritz. Change the rules in `orbit.zm`, save and reload. Stop the preview with Ctrl+C and run `zmath bundle MyRun -o Orbit.html` to share an offline page.

- `zmath new design MyVase` creates Quarta. Shape a vase in ZMath, inspect its mesh and export STL or OBJ in millimetres.
- `zmath new geometry MyScene` creates Crossing. Try a fast projectile, then reuse its fixed-point camera and collision functions in your own project.

ZMath owns the game rules, model geometry and collision math. The browser handles drawing and input in these three projects. Only preview projects you trust. For software rendering in ZMath, try `zmath new raster Sunset`.

## For native applications

Read tightly packed V14 words directly with the new read-only `v14le` binding. Generated C17 and C++11 headers can also combine checked, contiguous float32 reads for dot products that share input values. Rebuild your headers to use the [native changes](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.15/docs/NATIVE-HOST.md).

Choose the archive for your CPU. Windows x64 uses `zmath run` and omits the separate runner. The VS Code extension is a separate download. Portable binaries are unsigned. Compare downloads with SHA256SUMS.txt.
