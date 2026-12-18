import os
from datetime import timedelta

def get_env_or_default(key, default, type_=str):
    value = os.getenv(key)
    if value is None:
        return default
    if type_ == str:
        return value
    elif type_ == int:
        return int(value)
    elif type_ == bool:
        return value.lower() in ['true', '1', 't', 'y', 'yes']
    elif type_ == timedelta:
        return timedelta(seconds=int(value))
    else:
        raise ValueError(f'Unsupported type: {type_}')