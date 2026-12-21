import platform
import subprocess

PING_TIMEOUT_SECONDS = 5


def ping_ip(host):
    param = "-n" if "win" in platform.system().lower() else "-c"
    command = ["ping", param, "1", host]
    try:
        result = subprocess.run(
            command, stderr=subprocess.STDOUT, timeout=PING_TIMEOUT_SECONDS
        )
        return result.returncode == 0
    except (OSError, subprocess.SubprocessError):
        return False
