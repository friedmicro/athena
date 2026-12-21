import os

import LnkParse3

from config_lib.athena import AthenaConfig
from config_lib.windows_games import WindowsGamesConfig

windows_games = WindowsGamesConfig()
windows_exclusions = windows_games.fetch_exclude()
open_steam_direct = windows_games.fetch_open_steam_direct()


# Because Steam doesn't use lnk files.
def steam_template(program_name, url_destination):
    steam_path = windows_games.fetch_steam_path()
    if program_name in open_steam_direct:
        return f'"{windows_games.fetch_steam_path()}"'
    return f"""\"{steam_path}\" {url_destination}
""".format(steam_path=steam_path, url_destination=url_destination)


def lnk_template(program_name, target, arguments):
    return """cd \"{program_name}\"
\"{target}\" {arguments}
""".format(program_name=program_name, target=target, arguments=arguments)


def write_asset(bat_name, asset_contents):
    file_path = "./scripts/assets/" + bat_name
    with open(file_path, "w", encoding="utf-8") as file:
        file.write(asset_contents)
    return file_path


def parse_lnk(host):
    games_json = {}
    directory_path = "./data/" + host + "/lnk/native"
    entries = os.listdir(directory_path)
    athena_config = AthenaConfig()
    for file_name in entries:
        program_name = file_name.split(".")[0]
        asset_name = program_name + ".bat"
        if program_name in windows_exclusions:
            continue
        if not (".url" in file_name or ".lnk" in file_name):
            continue
        asset_path = ""
        if ".url" in file_name:
            url_destination = None
            with open(
                f"{directory_path}/{file_name}", "r", encoding="utf-8", errors="replace"
            ) as file:
                for line in file:
                    if line.strip().startswith("URL=") and "steam" in line:
                        url_destination = line.split("URL=", 1)[1].strip()
                        break
            if url_destination is None:
                continue
            contents = steam_template(program_name, url_destination)
            asset_path = write_asset(asset_name, contents)
        elif ".lnk" in file_name:
            with open(f"{directory_path}/{file_name}", "rb") as lnk_file:
                lnk = LnkParse3.lnk_file(lnk_file)
                lnk_json = lnk.get_json()
            working_directory = lnk_json["data"]["working_directory"]
            target = lnk_json["link_info"]["local_base_path"]
            arguments = ""
            if "command_line_arguments" in lnk_json["data"]:
                arguments = lnk_json["data"]["command_line_arguments"]
            contents = lnk_template(working_directory, target, arguments)
            asset_path = write_asset(asset_name, contents)
        games_json[program_name] = athena_config.generate_remote(asset_path, host)

    return games_json
