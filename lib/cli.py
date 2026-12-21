# Parse operation specific parameters
import json

FALSE_FLAG_VALUES = ("", "false", "0", "no", "off")


def parse_flag(value):
    if isinstance(value, bool):
        return value
    return str(value).strip().lower() not in FALSE_FLAG_VALUES


def parse_params(params, argument_is_json, param_count=1):
    operation = params[0]
    arguments = ""
    is_client = False
    if len(params) >= 2:
        if argument_is_json:
            arguments = json.loads(params[1])
            consumed = 2
        else:
            if param_count > 1:
                arguments = params[1 : 1 + param_count]
                consumed = 1 + param_count
            else:
                arguments = params[1]
                consumed = 2
        if len(params) == consumed + 1:
            is_client = parse_flag(params[consumed])
        else:
            is_client = False
    return operation, arguments, is_client
