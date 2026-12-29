# Orbit Spritz

Press Space or tap to start or switch tracks. Steer with Up and Down. Press P to pause or R to restart. Collect 24 stars in six laps before you run out of hearts.

Tap Space once per switch. Holding it does not repeat. Change the game rules in orbit.zm. Start with award or approach. The 60-bit state uses zmathCall with BigInt. Keep the field widths shown at the top of the source when changing scores or speeds. arcade.js wires the controls to the simulation and draws the scene. orbit.css styles the interface.

Try zmath run orbit.zm to run the built-in checks. A successful unchanged kernel returns 1. If you intentionally change a rule, update its expected result in main as well.

## Edit and run

Run `zmath new game MyProject` to create an editable copy with a generated JavaScript module. Open index.html in that copy, or use these commands in the project folder to build from the current source.

    zmath play .
    zmath bundle . -o my-version.html

Save and refresh the preview to compile again. Press Ctrl+C when finished. Bundle writes a new self-contained page. Both commands rebuild the .zm module from source. The original generated JavaScript is a snapshot. These commands leave it untouched. Use a fresh output name each time.

play.json lists each authored dependency. The generated script is named after the .zm module and is excluded from that list. Preview trusted projects only. The browser executes the project's JavaScript.
