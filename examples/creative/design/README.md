# Quarta

Use the sliders and presets to shape a hollow vessel, then orbit by dragging and zoom to inspect it. Export a closed triangle mesh to OBJ or STL. Dimensions are millimetres. Verify wall thickness, orientation and scale in a slicer before printing.

Edit profile, radius or spin in quarta.zm. The source uses micrometres and millidegrees. Check the default radius with zmath run quarta.zm. The original returns 63000. mesh.js builds the surface and files. It retains the most recent samples by input group so adjusting twist can reuse the original profile and heights. The exported geometry uses millimetres, Z up. The wall inset is radial and the perpendicular wall thickness varies. Glazes are preview-only. studio.js runs the viewport and controls.

## Edit and run

Run `zmath new design MyProject` to create an editable copy with a generated JavaScript module. Open index.html in that copy, or use these commands in the project folder to build from the current source.

    zmath play .
    zmath bundle . -o my-version.html

Save and refresh the preview to compile again. Press Ctrl+C when finished. Bundle writes a new self-contained page. Both commands rebuild the .zm module from source. The original generated JavaScript is a snapshot. These commands leave it untouched. Use a fresh output name each time.

play.json lists each authored dependency. The generated script is named after the .zm module and is excluded from that list. Preview trusted projects only. The browser executes the project's JavaScript.
