# Build your own game

Aster Run is a starter with a shared canvas, controls and clock. You can change the entire game while keeping the native window.

## Five drawing calls

Open `world.zm` and find the last function, `world`. Each drawing call receives the first and one-past-last row it may change. Always forward these arguments, even when a shape crosses the middle of the screen.

| Function in canvas.zm | Arguments after the two row bounds | Result |
| --- | --- | --- |
| `w_box` | x0, y0, x1, y1, RGB | Solid rectangle including both end pixels |
| `w_disc` | x, y, horizontal radius, vertical radius, RGB | Filled ellipse |
| `w_line` | x0, y0, x1, y1, radius, RGB | Thick stroke between two points |
| `w_tri` | x0, y0, x1, y1, x2, y2, RGB | Triangle with a half-open vertical interval |
| `w_triangle3` | x0, y0, z0, x1, y1, z1, x2, y2, z2, RGB | Projected triangle with all three depths positive |

Use `0xRRGGBB` colours. Draw distant surfaces first. There is no depth buffer. The camera looks along positive z from a height of 750. The horizon is at screen row 126. The focal length is 232 pixels. Use `w_px(x,z)` and `w_py(y,z)` to project individual vertices. Clip a face that crosses the camera plane before using these helpers. For example, changing the first 1400 to 900 in `w_triangle3(lo,hi,-400,560,1400,400,560,1400,0,850,1900,0xff7956)` brings the left corner closer to the camera. The built-in `w_face` in `world.zm` shows how projected winding selects the visible faces of a rotating crystal.

## A 48-second collection game

Make a separate project with `zmath new racer Catch`. Change only the final function of two files. Keep all the preceding definitions. This exercise reuses the pilot controls, title, pause, finish panel and score. Use arrows or WASD to chase a moving light. Hold Z to boost. Each catch changes the orbit and earns 100 points. The counter at the top shows elapsed seconds out of 48.

### 1. Update the state

In `Catch/game.zm`, replace everything from `fn g_race(` to the end of the file with the following code. Slots 18 and 19 store the marker position. When the clock is at zero the marker starts in the centre.

```zm
fn light_x(t: i64, catches: i64) -> i64:
    return 320 + i64(182.0*sin(f64(t)/90.0 + f64(catches)*2.1))

fn light_y(t: i64, catches: i64) -> i64:
    return 186 + i64(98.0*cos(f64(t)/75.0 + f64(catches)*2.1))

fn g_race(s: vec, keys: i64) -> i64:
    let x = s[18]
    let y = s[19]
    if s[1] == 0:
        x = 320
        y = 180
    let t = s[1]+1
    let speed = 4 + 3*((keys >> 8) & 1)
    let horizontal = ((keys >> 1) & 1) - (keys & 1)
    let vertical = ((keys >> 7) & 1) - ((keys >> 6) & 1)
    x = g_clamp(x+speed*horizontal,14,625)
    y = g_clamp(y+speed*vertical,55,345)
    let dx = x-light_x(t,s[12])
    let dy = y-light_y(t,s[12])
    if dx*dx+dy*dy <= 24*24:
        put(5,s[5]+100)
        put(16,max(s[16],s[5]+100))
        put(12,s[12]+1)
    put(1,t)
    put(2,t*1000/60)
    put(18,x)
    put(19,y)
    if t == 2880:
        put(0,4)
    return 1
```

### 2. Draw the scene

In `Catch/world.zm`, replace everything from `fn world(` to the end with the next block. Both rendering workers receive the same state. They never modify it.

```zm
fn world(lo: i64, hi: i64, s: vec) -> i64:
    w_box(lo,hi,0,0,639,359,0x151d43)
    for j in range(0,16):
        w_line(lo,hi,j*44-20,0,j*44-20,359,1,0x212c59)
    for k in range(0,9):
        w_line(lo,hi,0,44*k,639,44*k,1,0x212c59)
    let x = s[18]
    let y = s[19]
    if s[1] == 0:
        x = 320
        y = 180
    let a = light_x(s[1],s[12])
    let b = light_y(s[1],s[12])
    w_line(lo,hi,x,y,a,b,1,0x32497a)
    w_disc(lo,hi,a,b,17,17,0x854455)
    w_disc(lo,hi,a,b,12,12,0xff834f)
    w_glint(lo,hi,a,b,8,0xfff3bc)
    w_tri(lo,hi,x,y-15,x+13,y+10,x-13,y+10,0x64ffee)
    w_tri(lo,hi,x,y-15,x+13,y+10,x,y+5,0x369ddd)
    return 1
```

### 3. Play and change it

```powershell
zmath native-game Catch --check
zmath native-game Catch -o Catch.exe
.\Catch.exe
```

Press Space to begin. Try adjusting the orbit, the collision radius or the boost speed. Build to a fresh filename after each edit. This small exercise uses just one view. The executable’s `--check` and `--window-check` scenarios are specific to the original racer. Use the compiler’s `native-game Catch --check` to validate the edited source. To create your own replay controls, edit `demo_input` in `engine.zm`.

## Input and storage

The window sends a bit mask at 60 ticks per second. Left and right use 1 and 2. Space, R, focus loss and Tab use 4, 8, 16 and 32. Up, down and Z use 64, 128 and 256. The starter translates A, D, W and S to their matching directions. Space, R and Tab fire once per press. Escape always closes the window.

Read the previous tick with `s[index]`. Use `put(index,value)` to write the next tick. A write is visible after the current update returns. Each frame uses 64 signed integer slots. Slots 0–17 belong to Aster Run and the overlay. Slots 18–63 are free for your own project. The state starts at zero, apart from a chosen seed and camera. Nothing is saved to your account.

For a custom timing loop, the sample reserves mode 0 for the animated title, 1 for play, 2 for pause, 3 for a crash and 4 for the finish. A paused or finished scene redraws on input or window changes.

## How do I change the title?

Build to a fresh name such as `Catch.exe`. Windows reads the executable name for its caption at launch. `Aster.exe` keeps the special Aster Run title. To verify the final caption without taking focus, run `.\Catch.exe --caption-check` on a newly built copy. The large letters inside the game are separate artwork in `hud.zm`. The two edits above retain the starter artwork. Edit `hud.zm` to create a custom title and controls.
