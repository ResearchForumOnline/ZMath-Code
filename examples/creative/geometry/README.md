# Crossing

Select Pass through, Land inside, Go around or Graze. Compare the end position test with the full segment test. At the default coordinates B lies beyond the box. A point moves from A to B. The screen markers have no physical radius.

Edit geometry.zm for the maths and crossing.js for the scene. X, Y and Z have 256 ticks per unit. The segment verdict is exact for those integers. geo_entry(axis, ax, ay, az, bx, by, bz, x0, y0, z0, x1, y1, z1) returns an entry coordinate in ticks. Check geo_segment_box first. Reverse A and B for exit. Fractions are compared before rounding the final position. The Graze preset makes contact at a single point. Try zmath call geometry.zm geo_scale to check the scale. The reusable library does not need a main function.

## Edit and run

Run `zmath new geometry MyProject` to create an editable copy with a generated JavaScript module. Open index.html in that copy, or use these commands in the project folder to build from the current source.

    zmath play .
    zmath bundle . -o my-version.html

Save and refresh the preview to compile again. Press Ctrl+C when finished. Bundle writes a new self-contained page. Both commands rebuild the .zm module from source. The original generated JavaScript is a snapshot. These commands leave it untouched. Use a fresh output name each time.

play.json lists each authored dependency. The generated script is named after the .zm module and is excluded from that list. Preview trusted projects only. The browser executes the project's JavaScript.


# Geometry for ZMath Code 0.1.17

Use `geometry.zm` for camera transforms, picking, motion and collision checks. All public functions start with `geo_`. The library uses signed 64-bit integers and no floating-point operations, shared state or external packages.

## Project a point

Load `geometry.js` as a classic script before this example. In CommonJS, use `const g = require('./geometry.js').zmathNumber` instead of the first line. If you edit the source, run `zmath emit-host geometry.zm -o geometry.js` in a fresh output folder containing the source. The compiler refuses to replace an existing file. The filename determines the browser global.

```js
const g = ZMath_geometry.zmathNumber
const eye = [256, 0, -512]
const point = [512, 128, 512]
const basis = [[256, 0, 0], [0, 256, 0], [0, 0, 256]]
const [x, y, z] = basis.map(row => g('geo_view', ...point, ...eye, ...row))
const clip = g('geo_clip', x, y, z, 640, 360, 320, 16, 8192)
if (clip === 0) {
  const px = g('geo_px', x, z, 640, 320)
  const py = g('geo_py', y, z, 360, 320)
  console.log(px, py) // 400 140
}
```

One world unit is **256 ticks**. Camera rows are right, up and forward. Positive Z is ahead, positive Y points up, and screen rows increase downwards. Supply orthogonal rows. Each row is checked separately for a length between 255 and 257 ticks and components in ±256.

## Move and collide

The following continues the first example. The wall has zero thickness. A fast point crosses it even when neither endpoint touches it.

```js
const wall = [0, -256, -256, 0, 256, 256]
const halfway = g('geo_lerp', -512, 512, g('geo_smooth', 128))
const crossed = g('geo_segment_box', -512, 0, 0, 512, 0, 0, ...wall)
const touches = g('geo_sphere_box', 64, 0, 0, 64, ...wall)
const misses = g('geo_sphere_box', 65, 0, 0, 64, ...wall)
console.log(halfway, crossed, touches, misses) // 0 1 1 0
```

Boxes take minimum XYZ followed by maximum XYZ. Faces, edges and corners count as hits. A segment tests a moving point against a closed box. A sphere tests a single instant. Both return 1 for contact or 0 for separation.

## Function guide

Pass each triple as three separate integers. Axis indices 0, 1 and 2 select X, Y and Z.

| Function | Arguments and result |
|---|---|
| `geo_scale` | No arguments. Returns 256. |
| `geo_lerp`, `geo_smooth` | Blend two scalars with `(a,b,t)`, or ease a fraction with `(t)`. The fraction runs from 0 through 256. |
| `geo_length`, `geo_unit` | Use `(x,y,z)` for length or `(axis,x,y,z)` for one normalized component. Normalizing zero is invalid. |
| `geo_dot`, `geo_cross` | Pass two vectors, prepending the axis for a cross product component. Results retain eight fractional bits. |
| `geo_view` | Pass a point, camera position and one camera row. Returns one view coordinate. |
| `geo_px`, `geo_py` | Pass the matching view coordinate, positive depth, width or height, and focal length in pixels. The centre is the integer half-extent rounded down. |
| `geo_from_px`, `geo_from_py` | Use an in-bounds pixel instead of the first argument. Returns the view coordinate on its centre ray at that depth. Pixel rounding loses precision. |
| `geo_clip` | Pass view XYZ, width, height, focal length, near and far. Both depth limits are inclusive. Returns 0 when the rounded pixel is visible. |
| `geo_clip_word`, `geo_read_clip` | Encode a legal clip result as one V14 word or validate and decode it. |

Depth rejection gives 16 for too near or 17 for too far. Otherwise add side flags 1 left, 2 right, 4 top and 8 bottom. Clip before projecting points behind the camera.

Positions and box coordinates allow ±1,048,576 ticks. Vectors and interpolation endpoints allow ±2,097,152 ticks. Radii run from 0 through 2,097,152. View coordinates allow ±4,194,304. Near and far must be positive ordered view depths. Pixel dimensions and focal length run from 1 through 65,536. Results can exceed the input range of another operation. Check large dot products and inverse projections before reuse.

Rounding uses the nearest tick or pixel offset, with ties away from zero. Invalid arguments raise a range error in JavaScript.
