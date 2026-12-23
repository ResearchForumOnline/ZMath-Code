# Interoperability and coding agents

## Give this prompt to a coding assistant

> Use ZMath Code. Run zmath version and zmath spec. Read AGENTS.md. Create a small project or edit main.zm. Keep my original files. Check the source, run one normal and one invalid case, then show me the exact commands, output and any limits. Preview a website locally before exporting it. Do not deploy or call paid services without my permission.

With an MCP client that accepts a JSON server list, add the following to your user configuration. Change the command to an absolute path if your client does not inherit PATH.

~~~json
{"mcpServers":{"zmath":{"command":"zmath","args":["mcp"]}}}
~~~

The three tools are zmath_check, zmath_run and zmath_translate. They use standard input and output. They do not expose native compilation, command execution, file access or the OpenAI key. The client can have separate permissions and fees.

## Optional OpenAI coding agent

Start zmath studio --key, or zmath serve my-project --key. Enter your own key in the hidden local terminal prompt. A process environment variable named OPENAI_API_KEY also works. Open the agent section in Studio, select a model and describe one task. It compiles the returned code locally and tries one bounded input. Applying a draft updates the editor. Undo restores the previous buffer. Save the ZIP to keep your changes.

~~~sh
zmath models
zmath ask --key --starter website --out bakery.zm "Make an accessible bakery menu with prices and opening hours"
zmath preview bakery.zm
zmath ask --key --starter app --out quote.zm "Show total paint cost in pence at 1850 per tin"
zmath ask --key --starter chip --file examples/chip.zm --out next.zm --repair "Add tests for each existing prediction"
~~~

Options precede the prompt. Use --model with an ID printed by zmath models. Luna is selected by default. The optional repair shares a diagnostic and failed draft in a second API call. It never keeps retrying. Each request has a 4,096 output-token limit. The initial call sends your prompt, coding instructions and one source file. API charges can include reasoning tokens. The estimate in the UI is a rate card. Check [current pricing](https://developers.openai.com/api/docs/pricing), [model access](https://developers.openai.com/api/docs/models), the [Responses API](https://developers.openai.com/api/reference/resources/responses/methods/create) and [privacy notice](../PRIVACY.md). Never include keys or customer data in source or prompts. Submit a [content report](https://github.com/ResearchForumOnline/ZMath-Code/issues/new) without private information. Generated code can be wrong even if it runs.

## ZPython

Python can use any packages it normally has. Import the host adapter from the downloaded bindings/python directory, or copy that single file beside your Python project. Pass integer data through Python lists, tuples and NumPy arrays. Values are copied. No binary NumPy dependency is bundled.

~~~python
from zmath_code import ZMath
from statistics import mean
with ZMath() as z:
    print(z.dot([2, 3], [4, 5]))  # 23
    print(z.call("fn main(x:f64)->f64 {return sqrt(x);}", mean([7,11])))
    src = z.translate("def square(x: int) -> int:\n    return x*x\n")
    print(z.call(src, 7, entry="square"))
~~~

## ZJavaScript and ZTypeScript

Use the Node.js host. The adjacent .d.mts file describes its TypeScript types. The synchronous function starts a process per call. A server that needs throughput should keep a bridge open.

~~~js
import {zmath} from './bindings/js/index.mjs'
const r = zmath('fn main(a:vec,b:vec)->i64 {return dot(a,b);}',[[2,3],[4,5]])
console.log(r.value)
~~~

The Node helper checks safe integer bounds. Use Python or another exact 64-bit host for larger integers.

## Any host with pipes

Start zmath bridge and write a JSON object per line. Send one request at a time. Read one JSON reply per request. The source is compiled for each request. Supply scalar args in scalar parameter order and vectors in vector parameter order. Keep encoded requests below two MiB. Function return values are scalars. Use value5 for a numerical payload.

~~~json
{"action":"run","source":"fn main(a:vec,x:i64)->i64 {return a[1]+x;}","vectors":[[7,9]],"args":[3]}
~~~

## V14 results

The `v14` object in `zmath spec` lists the six symbols, their directions and every valid word in payload order. The bridge preserves the existing printable `value` of a z5 result. The additional `word` object exposes numbers directly. For instance, call this function from Python.

~~~python
from zmath_code import ZMath
with ZMath() as z:
    result = z.request('fn main() -> z5 { return pair("-0","0"); }')
    print(result["word"])
~~~

~~~json
{"payload":1,"raw14":7257,"indices":[0,2],"symbols":["−0","0"]}
~~~

Use `payload` for scalar z5 arguments and `raw14` for vector cells consumed by `zalign`. JSON numbers omit leading zeros. Format the first two fields as five and fourteen binary digits to reproduce the display. In TypeScript, `Result.word` is optional for compatibility with scalar and older replies. For portable code, check the built-in names and the presence of the new fields.

## Converting source

Use zmath import snippet.py -o snippet.zm, or pass a supported file directly to run. Source-language front ends support a small shared numeric subset of Python, JavaScript, TypeScript, C and C++. Examples include arithmetic functions with explicit results, simple loops, conditionals, integer vectors and selected math calls. These importers are not complete implementations of any of the five languages. They cannot install packages, evaluate arbitrary JavaScript or load Python modules. They do not import PHP or Rust. Use pipes or the native executable from those hosts.

Expect different overflow, type conversion, truthiness, scoping, division, operator precedence and library behavior. Write parentheses explicitly. Use integer inputs for integer functions and annotate floating-point functions. Always compare translated output to the original. Keep class hierarchies, asynchronous programs, databases, UI frameworks, network services and file I/O in the host.
