# Security and keys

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
