# You probably do not need this enabled
# This exists solely for people who are turning remote machines on and off
# with start_script and stop_script. You will need to set this up to start for your platform.
import time

from lib.config import read_json
from remote.manage import init_client_daemon, parse_state


def run_client_daemon():
    config = read_json("./config/client_daemon.json")
    poll_time = config["poll_time"]
    # Create the daemon indicator for the client
    init_client_daemon()
    while True:
        try:
            parse_state()
        except Exception as error:
            print(f"Error while parsing state: {error}")
        # poll for this file once per minute
        time.sleep(poll_time)


if __name__ == "__main__":
    run_client_daemon()
