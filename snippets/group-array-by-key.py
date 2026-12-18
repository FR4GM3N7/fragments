def group_by(arr, key_func):
    result = {}
    for item in arr:
        key = key_func(item)
        if key not in result:
            result[key] = []
        result[key].append(item)
    return result