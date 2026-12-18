def pick(obj, keys):
    return {k: obj[k] for k in keys if k in obj}

def omit(obj, keys):
    return {k: obj[k] for k in obj if k not in keys}