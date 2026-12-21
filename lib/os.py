import getpass
import os
import platform
import shutil
import subprocess
import sys


def get_os_delimiter():
    os_in_use = platform.system().lower()
    path_delimiter = "/"
    if "win" in os_in_use:
        path_delimiter = "\\"
    return path_delimiter


def open_script(script_name):
    os_in_use = platform.system().lower()
    if "linux" in os_in_use:
        os_ext = ".sh"
        cmd = ["/bin/bash"]
    elif "darwin" in os_in_use:
        os_ext = ".sh"
        cmd = ["/bin/zsh"]
    elif "win" in os_in_use:
        os_ext = ".bat"
        cmd = ["C:\\WINDOWS\\system32\\cmd.exe", "/c"]
    else:
        print("Unsupported OS")
        return
    trailing_slash = get_os_delimiter()
    script_directory = os.getcwd()
    script_full = f"{script_directory}{trailing_slash}{script_name}{os_ext}"
    try:
        result = subprocess.run(cmd + [script_full])
    except OSError as e:
        print(f"{script_name} script failed to start: {e}", file=sys.stderr)
        return 1
    if result.returncode != 0:
        print(f"{script_name} script exited with {result.returncode}", file=sys.stderr)
    return result.returncode


def write_file(path, contents, is_executable):
    # Copy over game script, utilities, etc...assume full path
    # If $home$ or $desktop$ copy to the respective directory...this is OS agnostic, these do the same
    path = os_path_replace(path)
    # For Linux only, should the file be executable
    with open(path, "wb") as file:
        file.write(contents.encode("utf-8"))
    if is_executable:
        os.chmod(path, 0o775)


def os_path_replace(path):
    path = path.replace("~", "$home$")
    path = path.replace("$desktop$", "$home$")
    os_in_use = platform.system().lower()
    if "linux" in os_in_use:
        # Assume this is running under your user account on Linux
        username = getpass.getuser()
        path = path.replace("$home$", f"/home/{username}")
    elif "darwin" in os_in_use:
        username = getpass.getuser()
        path = path.replace("$home$", f"/Users/{username}")
    elif "win" in os_in_use:
        # Window environment variables
        drive = os.environ["HOMEDRIVE"]
        home = os.environ["HOMEPATH"]
        path = path.replace("$home$", f"{drive}\\{home}\\Desktop")
        if not os.path.exists(path):
            path = path.replace("Desktop", "OneDrive\\Desktop")
        path = path.replace("/", "\\")
    return path


# Recursively copy and create tree of directories\files
def copy_all_contents(src, dest, set_executable=False, skip_directory=False):
    for filename in os.listdir(src):
        src_file = src + "/" + filename
        dest_file = dest + "/" + filename
        if not skip_directory and os.path.isdir(src_file):
            os.makedirs(dest_file, exist_ok=True)
            copy_all_contents(src_file, dest_file, set_executable)
        else:
            shutil.copyfile(src_file, dest_file)
            if set_executable:
                os.chmod(dest_file, 0o775)


# mkdir -p: create if does not exist, continue if is does
def mkdirp(target):
    if not os.path.exists(target):
        os.makedirs(target)
