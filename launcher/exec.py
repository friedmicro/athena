import multiprocessing
import os
import platform
import subprocess
import sys
import time

import requests

from config_lib.athena import AthenaConfigItem
from config_lib.emulators import EmulatorConfig
from config_lib.web import WebConfig
from launcher.time_keep import time_counter_loop
from lib.config import read_json
from remote.exec import daemon_start, daemon_stop, execute_client_remote
from remote.manage import start_remote, stop_remote

time_configuration = read_json("./config/time_config.json")


def activity_program_name(selected_item):
    if isinstance(selected_item, dict):
        name = selected_item.get("name")
        if name:
            return name
        for key in ("asset", "script", "web"):
            value = selected_item.get(key)
            if value:
                base = os.path.basename(str(value).rstrip("/"))
                if base:
                    return os.path.splitext(base)[0]
    return "unknown"


def activity_base_url():
    url = time_configuration.get("game_activity_url", "").strip()
    return url.rstrip("/") if url else ""


def activity_reachable(url):
    try:
        resp = requests.get(url + "/healthz", timeout=2)
        return resp.status_code == 200
    except requests.RequestException:
        return False


def activity_is_allowed(url, program):
    try:
        resp = requests.get(
            url + "/api/allowed", params={"program": program}, timeout=5
        )
        if resp.status_code != 200:
            return True  # be lenient if the server errors
        data = resp.json()
        if not isinstance(data, dict):
            raise RuntimeError(f"activity server answered {data!r}, expected a JSON object")
        return bool(data.get("allowed", True))
    except (requests.RequestException, ValueError):
        return True


def activity_post(url, path, **kwargs):
    try:
        resp = requests.post(url + path, timeout=5, **kwargs)
    except requests.RequestException as e:
        print(f"activity {path} failed: {e}", file=sys.stderr)
        return
    if resp.status_code < 200 or resp.status_code >= 300:
        print(f"activity {path} failed: HTTP {resp.status_code}", file=sys.stderr)


def activity_request_start(url, program):
    activity_post(url, "/api/start", json={"program": program})


def activity_request_stop(url):
    activity_post(url, "/api/stop")


def activity_elapsed_baseline(activity_url, program):
    try:
        resp = requests.get(
            activity_url + "/api/allowed", params={"program": program}, timeout=3
        )
        if resp.status_code == 200:
            data = resp.json()
            if not isinstance(data, dict):
                raise RuntimeError(f"activity server answered {data!r}, expected a JSON object")
            if isinstance(data.get("today_seconds"), (int, float)):
                return int(data["today_seconds"])
    except (requests.RequestException, ValueError):
        pass
    return 0


def launch_program_with_timer(selected_item, activity_url, program_name):
    baseline = activity_elapsed_baseline(activity_url, program_name)
    timer = multiprocessing.Process(target=time_counter_loop, args=(baseline,))
    timer.start()
    try:
        launch_program(selected_item)
    finally:
        timer.terminate()


def launch_program(selected_item: AthenaConfigItem):
    if selected_item.has_script_override():
        subprocess.run([selected_item.script])
    elif selected_item.is_emulator():
        emulator_config = EmulatorConfig().fetch_emulator(selected_item.emulator)
        asset = selected_item.asset
        emulator_exec = emulator_config.exec.replace("{rom_path}", asset)
        subprocess.run([emulator_exec], shell=True)
    elif selected_item.is_layer():
        if selected_item.is_waydroid():
            subprocess.run(
                ["waydroid app launch " + selected_item.asset + " &"], shell=True
            )
    elif selected_item.is_web():
        web_config = WebConfig()
        os_in_use = platform.system().lower()
        if web_config.fetch_close_existing():
            kill_exec = "killall " + web_config.fetch_browser()
            if "win" in os_in_use:
                browser_binary = web_config.fetch_browser().split("/")[-1]
                kill_exec = "taskkill /IM " + browser_binary
            subprocess.run([kill_exec], shell=True)
            # Give the process time to gracefully close
            time.sleep(2)
        browser_exec = web_config.fetch_browser() + " "
        if web_config.fetch_kiosk():
            browser_exec += "--kiosk "
        browser_exec += selected_item.web
        subprocess.run([browser_exec], shell=True)
    elif selected_item.is_remote():
        execute_client_remote(selected_item)
    else:
        raise ValueError("item has no script, emulator, layer, web or remote entry to launch")


def setup_and_launch(is_logging_time, selected_item):
    activity_url = activity_base_url()
    activity_enabled = is_logging_time and bool(activity_url) and activity_reachable(activity_url)
    program_name = activity_program_name(selected_item)
    if activity_enabled:
        if not activity_is_allowed(activity_url, program_name):
            print(
                time_configuration.get(
                    "time_limit_reached", "You have reached your gaming limit for today"
                )
            )
            sys.exit(42)
        activity_request_start(activity_url, program_name)
    try:
        selected_item = AthenaConfigItem(selected_item)
        start_remote(selected_item)
        if activity_enabled:
            launch_program_with_timer(selected_item, activity_url, program_name)
        else:
            launch_program(selected_item)
        stop_remote(selected_item)
    finally:
        if activity_enabled:
            activity_request_stop(activity_url)


def headless_start(selected_item):
    selected_item = AthenaConfigItem(selected_item)
    start_remote(selected_item)
    daemon_start(selected_item)


def headless_stop(selected_item):
    selected_item = AthenaConfigItem(selected_item)
    stop_remote(selected_item)
    daemon_stop(selected_item)
