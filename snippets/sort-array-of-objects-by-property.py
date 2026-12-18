def sortBy(arr, *keys):
    return sorted(arr, key=lambda x: tuple(x[key] for key in keys))