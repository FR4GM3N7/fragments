def deepMerge(*dicts):
    result = {}
    for d in dicts:
        for key, value in d.items():
            if isinstance(value, dict):
                result[key] = deepMerge(result.get(key, {}), value)
            else:
                result[key] = value
    return result