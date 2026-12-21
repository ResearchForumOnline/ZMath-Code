# Automatic vector simulation

The VM and Go native backend use four private accumulators for dot and zdot. The regular terminal, Studio and JSON bridge need no configuration. Run the examples from the system terminal.

~~~sh
zmath q
zmath q 1 0
zmath q digit
zmath q digit --help
zmath profile examples/automatic.zm
~~~

Inside the ZMath terminal, type `:q` or `:q digit` to try either example without changing your draft. Use `:q digit ..####.. .##..##. .#....#. .#....#. .#....#. .#....#. .##..##. ..####..` to draw a zero.

## What runs

The XOR example uses a two-qubit CPU statevector simulation and four hand-chosen weights. The [digit program](../../models/digit.zm) uses a classifier trained offline. It makes a prediction even when a drawing is ambiguous. Each dot product has four logical lanes on the same CPU. The profiler reports model cycles, separate from elapsed time and explicit MAC state. Neither example needs a cloud service.

## Model check

The data come from E. Alpaydin and C. Kaynak (1998), [Optical Recognition of Handwritten Digits](https://doi.org/10.24432/C50P49), UCI Machine Learning Repository, [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). The 64 integer features are centered by subtracting eight. Training uses the 3,823 rows in optdigits.tra. For each digit the script chooses distinct starting rows using a fixed random seed and runs 20 rounds of nearest-center assignments and rounded means. Empty clusters keep their previous center. Test labels stay outside the classifier.

On the fixed 1,797-row optdigits.tes split the one-center model correctly classified 1,605 digits and the eight-center model correctly classified 1,728. Ordinary integer inputs and the V14 representations gave the same predictions. This tests one classification task. It does not demonstrate a quantum advantage or predict results on arbitrary drawings.

The embedded model contains 80 centers with 64 coefficients each. Each coefficient occupies one V14 word in a packed 8,960-byte stream. The same 5,120 signed values would require 3,200 bytes packed at five bits per value. The classifier validates every word before use. The 32-word table has minimum Hamming distance six. Changing one through five positions within a word always produces an invalid word. A replacement by a different valid word can go undetected. This is a check for data errors. It offers no authenticity guarantee. See [NOTICE](../../NOTICE) for the table and model credits.

## Reproduce

Run from a full Git checkout with Go, Python 3.12 and NumPy 2.2.6. Use new output directories for each run. Download the [UCI archive](https://archive.ics.uci.edu/static/public/80/optical+recognition+of+handwritten+digits.zip) as digits.zip only if you want to repeat the training and holdout checks. The test confirms its SHA-256 before reading it.

~~~sh
go test -run 'TestAutomatic|TestDigitModel|TestQCommand' .
go build -o build/zmath .
python bench/automatic/digits.py build/zmath digits.zip build/digit-results 15
python bench/automatic/compare.py build/simulator-results 31
~~~

On Windows use build/zmath.exe in the build and Python commands. With ZMATH_DIGITS_ZIP set to the archive path, `go test -v -run TestOptdigitsHoldout .` checks the embedded model directly against a separate scalar squared-distance implementation.

The digit benchmark alternates raw and V14 requests in randomized order through one local JSON bridge. It includes input transfer, parsing and program execution. Training, source generation, encoding, process startup and decoding the reply are outside the timer. The eight-center benchmark supplies the precomputed squared norms as biases. The interactive command recomputes them from its embedded weights.

The separate runtime comparison builds the same Go probe against round 22 and the current source tree. It checks matching answers, randomizes the order within each pair and excludes two warmups. It reports the median of paired old/new timings with a 5,000-resample percentile interval. Results from these tests never count toward either 45-comparison compiler score. All work here runs on a conventional CPU.

Original implementation by Shafaet Brady Hussain with OpenAI Codex assistance in programming, testing and analysis.
