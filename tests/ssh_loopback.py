"""Optional integration test. Requires OpenSSH and AsyncSSH, no remote account.
An ephemeral loopback listener accepts one test identity and two fixed commands.
Run with ZMATH set to the local executable. No changes to user SSH configuration.
"""
import asyncio
import json
import os
from pathlib import Path
import tempfile
import subprocess
import asyncssh

exe = os.environ["ZMATH"]
requests = []
client_key = asyncssh.generate_private_key("ssh-ed25519")
server_key = asyncssh.generate_private_key("ssh-ed25519")


class Server(asyncssh.SSHServer):
    def public_key_auth_supported(self):
        return True

    def validate_public_key(self, username, key):
        return username == "tester" and key == client_key.convert_to_public()


async def run_bridge(session):
    command = session.command
    if command not in ("zmath bridge", '"$HOME/.local/bin/zmath" bridge'):
        session.exit(127)
        return
    data = await session.stdin.read(2**21 + 16384)
    requests.append((command, json.loads(data)))
    # No shell or general command service. Exercise the actual local binary.
    proc = await asyncio.create_subprocess_exec(
        exe, "bridge", stdin=asyncio.subprocess.PIPE,
        stdout=asyncio.subprocess.PIPE, stderr=asyncio.subprocess.PIPE)
    out, err = await proc.communicate(data)
    session.stdout.write(out)
    session.stderr.write(err)
    session.exit(proc.returncode)


async def test():
    async with asyncssh.listen(
        "127.0.0.1", 0, server_factory=Server, server_host_keys=[server_key],
        process_factory=run_bridge, encoding=None, login_timeout=10
    ) as server:
        port = server.get_port()
        with tempfile.TemporaryDirectory() as root:
            base = Path(root)
            identity = base / "test_key"
            identity.touch(mode=0o600, exist_ok=False)
            if os.name == "nt":
                # Limit only this new, empty test file before writing the temporary key.
                user = subprocess.check_output(["whoami"], text=True).strip()
                subprocess.run(["icacls", str(identity), "/inheritance:r", "/grant:r",
                                user + ":(F)"], check=True, stdout=subprocess.DEVNULL)
            client_key.write_private_key(identity)
            known = base / "known_hosts"
            known.write_bytes(b"")
            cfg = base / "ssh_config"
            cfg.write_text(
                f'Host zmath-loopback\n  HostName 127.0.0.1\n  Port {port}\n'
                f'  IdentityFile "{identity.as_posix()}"\n'
                f'  UserKnownHostsFile "{known.as_posix()}"\n'
                '  IdentitiesOnly yes\n  IdentityAgent none\n'
                '  GlobalKnownHostsFile none\n  LogLevel ERROR\n', encoding="utf8")
            source = base / "sample file.zm"
            text = 'fn main(x: i64) -> i64:\n    print("Local α", x)\n    return x\n'
            source.write_bytes(text.encode())

            async def call(*options):
                p = await asyncio.create_subprocess_exec(
                    exe, "ssh", "-F", str(cfg), *options, "tester@zmath-loopback",
                    str(source), "9007199254740993", stdout=asyncio.subprocess.PIPE,
                    stderr=asyncio.subprocess.PIPE)
                out, err = await asyncio.wait_for(p.communicate(), 20)
                return p.returncode, out.replace(b"\r\n", b"\n"), err

            status, _, err = await call()
            assert status != 0 and not requests and b"host key" in err.lower(), err
            known.write_bytes(f"[127.0.0.1]:{port} ".encode() + server_key.export_public_key())
            for opts in [(), ("--user-bin",)]:
                status, out, err = await call(*opts)
                assert status == 0, err
                assert out == "Local α 9007199254740993\n9007199254740993\n".encode(), out
                assert requests[-1][1] == {
                    "action": "run", "source": text, "args": [9007199254740993]}
            assert [x[0] for x in requests] == ["zmath bridge", '"$HOME/.local/bin/zmath" bridge']
            print("Loopback OpenSSH passed. Unknown host rejected. Both commands preserved UTF-8 and 64-bit integers.")


if __name__ == "__main__":
    asyncio.run(test())
