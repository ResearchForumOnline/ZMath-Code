# Run ZMath Code on a server

Use the regular terminal if the project is already on the server. Use the SSH command when the source file is on your computer and the server will run it. Both paths use the same interpreter.

## Already signed in

Install ZMath Code in your own account on the host. On Linux or macOS the default launcher is in `~/.local/bin`. On Windows open a fresh terminal after installation. In the project folder, run

~~~sh
zmath version
zmath check main.zm
zmath run main.zm 21 2
~~~

For the example below, the last command prints 42.

~~~text
fn main(x: i64, y: i64) -> i64:
    return x * y
~~~

## Run a local file remotely

Install the OpenSSH client and ZMath Code on your computer. The server needs ZMath Code and an SSH account that you are allowed to use. Use the same compiler version on both ends. Verify the server fingerprint independently with its administrator before first use. Test a normal SSH login and arrange non-interactive authentication with your administrator. ZMath will reject an unknown or changed host key.

Save the example as `main.zm`. Replace `alice@lab` with your account and host or a trusted alias from your SSH configuration.

~~~sh
zmath ssh alice@lab main.zm 21 2
~~~

This requests `zmath bridge` on the server. If the non-interactive shell on Linux or macOS cannot find your per-user installation, run

~~~sh
zmath ssh --user-bin alice@lab main.zm 21 2
~~~

That form uses the fixed command `"$HOME/.local/bin/zmath" bridge`. Windows hosts need the first form with zmath on the remote PATH. For a non-default port, IPv6 address or alternate login name you can use an OpenSSH Host alias. The optional `-F` argument selects a trusted SSH configuration file. Only use a file you control. SSH configuration can run local helper programs.

## What crosses the connection

The CLI reads and checks one UTF-8 .zm file and its numeric arguments locally. It sends the full source, **including comments**, and the arguments in a JSON request on standard input. They are never inserted into a command string. The receiver sees the source and may record it. The server operator controls the result. Use a trusted host and avoid secrets. Local Studio project files, key files and the AI workspace are not part of this request. Your OpenSSH client manages authentication and its own configuration.

The CLI requests batch authentication, host key checks, no terminal, no agent or X11 forwarding, no port forwarding, no reuse of a control socket and no LocalCommand. A remote shell banner on standard output can corrupt the reply. Set login messages to interactive mode only. The connection timeout is 12 seconds, with an overall client deadline of 90 seconds. A timeout does not promise cancellation on the server. ZMath does not retry.

## Why are there limits?

The interpreter has no primitives for SSH, file access, network requests or shell commands. A .zm file cannot initiate a remote run. The user chooses the remote action in the desktop CLI. For file or database work use a trusted Python or JavaScript host and pass validated inputs through the bridge. Use operating-system isolation when running untrusted software. Generated native executables require normal executable review.

A normal run or bridge request has 50 million units of execution budget. Studio, browser and MCP runs have 5 million. Some operations consume more than one unit. Source and output each have a 1 MiB cap. SSH also checks that the encoded request fits one bridge line. Keep the compute function small and split large workloads into separate calls.

## Optional integration test

Use Python with AsyncSSH and a system OpenSSH client. Set ZMATH to the full local executable path and run `python tests/ssh_loopback.py`. It binds a temporary loopback port, generates a disposable identity and host key, checks that a new host is rejected, then runs both fixed commands against the actual local bridge. It requires no external account and changes no user SSH settings. This checks the transport and data. It does not test remote login shells, server packages or internet latency.

See [OpenSSH client options](https://man.openbsd.org/ssh.1) and [SSH configuration](https://man.openbsd.org/ssh_config.5).
