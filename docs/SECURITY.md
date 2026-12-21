# Security and keys

## What runs where

| Component | Default controls | What to protect |
| --- | --- | --- |
| VM and local AI checks | Defined language operations, instruction budget, vector bounds, allocation and output limits. No language functions for shell, filesystem, network or environment access. | Only pass the source and values you intend to process. Use OS isolation for genuinely untrusted workloads. |
| Studio | Loopback only, random session URL, independent request token, exact host and origin checks, per-response script nonce, script-disabled preview frame. | Keep the local link private. It can unlock access to code and optional API requests while Studio runs. Close Studio in the terminal when finished. |
| Preview | Random loopback link, no-store, no referrer, restrictive sandbox and content policy. | Browser history and local processes may see links. Exported HTML opened elsewhere has no Studio sandbox. |
| Native builds | Go and C compilers receive an explicit list of OS, SDK and tool configuration variables. Private API variables are omitted. | Compilers and executables still have your OS account privileges. Use trusted tools and projects. |
| Optional agent | Explicit requests, bounded source and prompt, output parsed and checked locally. No automatic shell or filesystem tools for the model. | Check the selected source for secrets. API billing and data sharing apply. Inspect edits before applying. |

The regression suite checks expected behavior, including wrong keys and modified sealed data. It does not establish security against all attacks or establish a ranking against other languages.

## Optional protection at rest

The default workflow uses local plaintext. A public .zmb includes a checksum for accidental changes. Anyone can replace both data and checksum. V14 distance detects certain bit changes. It provides no secrecy or sender authentication.

To protect a compiled artifact at rest, run the following in your own trusted directory.

~~~sh
zmath build main.zm --seal -o private.zms
zmath keys
zmath run private.zms
~~~

The first sealed build creates two independent 32-byte keys when both are absent. The default location is the operating system's user configuration directory under ZMathCode. Set ZMATH_HOME to choose a private directory and ZMATH_SECOND_KEY to the full path of a file on separate storage before creating a pair. The default colocated keys do not provide two-party control. Running a sealed file requires both keys on the executing system. Back up both keys in separate protected locations. If one disappears, restore it. Generating unrelated keys cannot restore access.

Go's standard [AES](https://pkg.go.dev/crypto/aes) and [random-nonce GCM](https://pkg.go.dev/crypto/cipher#NewGCMWithRandomNonce) protect a fresh per-build data key. Its first wrap uses key A. Its second wrap uses B. Domain labels distinguish the two wraps and the program body. Randomness comes from the operating system. No hardware quantum randomness is needed. The binary header discloses format and approximate size. The original source, editor, exported project, standalone executable, data streams, command history and output remain outside this protection. Windows file security depends on directory ACLs. The host can access process memory and keys.

Treat third-party code, generated HTML and native executables as untrusted. Resource checks reduce mistakes. The VM has no language-level file, network or shell operations. It is not an audited security boundary. Never expose Studio or preview ports on a public interface. Native compilation launches tools on your PATH. Use trusted compilers. Avoid sharing environment credentials with build processes.

Report issues through the [project](https://github.com/ResearchForumOnline/ZMath-Code/issues). Keep security-sensitive details, tokens, keys and private code out of public reports.
