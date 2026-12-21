# Input provenance

All file processing uses bytes only. No downloaded executable or HTML is run. See [fixtures.py](fixtures.py) for the exact URLs, order and conversion, [inputs.json](inputs.json) for sizes and SHA-256. The project's Apache licence covers original software. Input rights stay with their respective authors.

* The [TalkToAI snapshot](https://7851b30b.talktoai-org.pages.dev/) by Shafaet Brady Hussain supplies 14 public HTML documents in the PAGES list, joined with LF, and the blue channel of assets/zba-atlas.png in row-major order. Original content rights reserved. Included as research inputs only.
* [Cycle Memory clock.csv](https://github.com/ResearchForumOnline/research/blob/577c79ff9b75ea83fbb66902dcbe429a6fd46299/papers/cycle-memory-1.0/results/clock.csv) by Shafaet Brady Hussain supplies the rectangle dimensions. CRLF converted to LF. [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
* The Windows amd64 programs from [0.1.1](https://github.com/ResearchForumOnline/ZMath-Code/releases/tag/v0.1.1) and [0.1.2](https://github.com/ResearchForumOnline/ZMath-Code/releases/tag/v0.1.2) are fetched separately, checked and read as data. The software and bundled components retain their original terms.
* Hebrail, G. & Berard, A. (2006). [Individual Household Electric Power Consumption](https://doi.org/10.24432/C58K54) [Dataset]. UCI Machine Learning Repository. [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Derived watts.bin keeps 2,075,259 rows in order, takes only Global_active_power, converts kW to integer watts, substitutes 65535 for missing readings and packs as little-endian unsigned 16-bit values.

Run `python bench/practical/fixtures.py` to prepare the fixed inputs. The optional `--rebuild` path uses original public sources and Pillow and verifies the snapshot hashes. An upstream change or a retired URL may prevent regeneration.
