def getByPath(obj, path):
    keys = path.split('.').copy()
    while keys:
        key = keys.pop(0)
        if isinstance(obj, dict) and key in obj:
            obj = obj[key]
        elif isinstance(obj, list) and key.isdigit() and int(key) < len(obj):
            obj = obj[int(key)]
        else:
            return None
    return obj