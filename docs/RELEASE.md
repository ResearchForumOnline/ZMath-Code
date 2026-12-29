# ZMath Code 0.1.16

[Download for Windows, Linux or macOS](https://github.com/ResearchForumOnline/ZMath-Code/releases/tag/v0.1.16).

## Make a native game

```powershell
zmath new racer MyFlight
zmath native-game MyFlight --check
zmath native-game MyFlight -o Aster.exe
.\Aster.exe --glow
```

Fly [Aster Run](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.16/examples/racer/README.md) in perspective or overhead. Press Space to start and Tab to change views. Collect mint diamonds, steer clear of red barriers and finish with shields intact. Try the [two-edit game tutorial](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.16/examples/racer/MAKING-GAMES.md) to build a different game.

The editable ZMath sources implement flight, projection, rasterization and the HUD. The native adapter handles controls, timing, presentation and optional spiral lighting. Source checks use ZMath alone. Building requires a trusted local C17 compiler such as Zig. Windows supports the interactive game. All desktop targets include the headless source check, replay and frame export paths.

## Try the ZChip research examples

```text
zmath new schedule Lab
zmath run Lab/team.zm
zmath run Lab/policy.zm
zmath run Lab/orbit.zm
```

Explore [V14 scheduling decisions](https://github.com/ResearchForumOnline/ZMath-Code/blob/v0.1.16/examples/schedule/README.md) on synthetic loads. Compare two and four workers, model a guarded six-worker trial and inspect the offsets used by the glow renderer. These exercises do not change your PC’s settings.

Choose the download matching your CPU. On Windows x64 use `zmath run`. The VS Code extension is a separate asset. Check portable downloads against SHA256SUMS.txt. Portable binaries are unsigned.
