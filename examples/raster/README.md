# Draw a sunset with ZMath Code

Render a 960 × 540 sailboat scene on the CPU. The 288 triangles include a folded sail, distant mountains, a sun, and reflections. The C program submits the boat first. The mountains and sky come later, so visible foreground pixels depend on the depth test.

## Quick start

Run these commands in the folder containing raster.zm. Use ZMath Code 0.1.13 or newer and a C17 compiler. No window, network connection, GPU, or graphics library is needed.

~~~sh
zmath check raster.zm
zmath run raster.zm
~~~

The portable example prints 6. It counts the pixel centers covered by one small triangle. Its three port functions are test stubs. For real pixel output, use the generated native header.

**If your starter already contains raster.h, skip the generation step.** In a source checkout, generate it once with this exact name and binding order.

~~~sh
zmath emit-host raster.zm -o raster.h --bind "depth:i32,store_depth:i32,store_rgb:u8"
~~~

On Linux or macOS, build and run with a C compiler.

~~~sh
cc -std=c17 -O2 check.c -o check -lm
cc -std=c17 -O2 render.c -o render -lm
./check
./render sunset.ppm
~~~

On Windows, these commands work in PowerShell with Zig on PATH.

~~~powershell
zig cc -std=c17 -O2 check.c -o check.exe
zig cc -std=c17 -O2 render.c -o render.exe
.\check.exe
.\render.exe sunset.ppm
~~~

Open sunset.ppm in a viewer that supports binary PPM (P6). The renderer refuses to replace an existing file. For a second run choose a different name. Try changing the sail colors in the boat function in render.c, then rebuild render. To edit the rasterizer, start a fresh directory with raster.zm, target.h, render.c and check.c. Generate raster.h again there before compiling both programs.

## What runs where

- **raster.zm** validates the geometry, clips the search rectangle to the viewport and current strip, normalizes winding, steps integer edge functions, computes barycentric depth and RGB, performs the depth test, and writes the pixels.
- **target.h** binds the host arrays and splits a draw into strips. **render.c** supplies screen-space geometry and colors, clears the buffers, checks that every pixel was drawn, and writes the final image.
- **check.c** compares color and depth after each draw with an independent horizontal-ray crossing test and an affine plane solver. The 490 comparisons cover shared edges in both submission orders, subpixel vertices, partial clipping, degeneracy, depth ties, randomized overlapping triangles, extreme coordinates, multi-strip frames and row padding. Ten additional cases reject bad dimensions, malformed geometry, missing storage or short buffers.

## Submit a triangle

Use bind_target from target.h to supply a private RGB byte array and an int32_t depth array. The stride is measured in pixels, including any padding. Each buffer needs space for height × stride pixels. RGB uses three bytes per pixel in R, G, B order. Pass the actual element counts. Initialize depth to 65535 and choose any background RGB color.

~~~c
int64_t v[18] = {
    10*16, 10*16, 30, 255,  20,  10,
    90*16, 15*16, 80,  20, 255,  80,
    45*16, 80*16, 50,  10,  70, 255
};
zmh_result result = draw(&canvas, v);
~~~

Each vertex contains x and y in sixteenths of a pixel, depth from 0 through 65534 and three color channels from 0 through 255. The origin is the top left. A smaller depth wins. Equal depth preserves the first fragment. Samples lie at pixel centers. Adjacent triangles share a top-left edge rule so each boundary sample belongs to one side. Color and depth are rounded to the nearest integer with ties upward.

Check result.error before using result.value, the number of depth-passing pixels. A failed call can leave partial writes. Discard the back buffer on failure. Keep both arrays alive for the whole draw, bind both depth ports to the same storage, and synchronize concurrent use. The caller owns allocation and must supply 18 readable int64_t values for each draw.

## Limits

Width and height are each 1–4096. The stride must be between width and 8192. Coordinates are bounded to ±524288 in subpixel units (±32768 pixels) so all edge products and weighted sums fit signed 64-bit arithmetic. Each ZMath call considers at most 4096 target pixels under the native instruction budget. The host loops over as many strips as needed. The portable smoke test uses a private vector, so allow the generated module 64 KiB of stack scratch space plus normal call frames.

This is a small opaque, screen-space rasterizer. It uses affine RGB interpolation and a single sample per pixel. Camera transforms, near-plane clipping, perspective-correct texture coordinates, blending, antialiasing and display presentation are outside its scope.
