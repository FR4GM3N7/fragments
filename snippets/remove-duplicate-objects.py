def uniqueBy(arr, key):
    return list({item[key]: item for item in arr}.values())