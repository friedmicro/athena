import subprocess
import sys
import time

import requests

from lib.config import read_json

time_configuration = read_json("./config/time_config.json")


def athena_check():
    timekeeper_url = str(time_configuration.get("time_tracker_url", "")).strip()
    if not timekeeper_url:
        return
    try:
        response = requests.get(timekeeper_url, timeout=5)
    except requests.RequestException:
        return
    if response.status_code == 200:
        try:
            data = response.json()
            break_met = data["break_met"]
        except (ValueError, KeyError, TypeError):
            print("Malformed response from the timekeeper")
            sys.exit(1)
        if not break_met:
            print("You still have a bit of work to do today")
            sys.exit(42)


def time_counter_loop(initial_elapsed):
    current_time = initial_elapsed
    first_warning = False
    final_warning = False
    while True:
        time.sleep(1)
        current_time += 1
        if (
            current_time > time_configuration.get("first_warning_time", 0)
            and not first_warning
        ):
            first_warning_hook = time_configuration.get("first_warning_hook")
            if first_warning_hook:
                subprocess.call(first_warning_hook, shell=True)
            first_warning = True
        if (
            current_time > time_configuration.get("final_warning_time", 0)
            and not final_warning
        ):
            final_warning_hook = time_configuration.get("final_warning_hook")
            if final_warning_hook:
                subprocess.call(final_warning_hook, shell=True)
            final_warning = True
