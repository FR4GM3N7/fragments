def formatBytes(bytes, decimals=2):
    if bytes == 0:
        return '0 Bytes'
    size_name = ('Bytes', 'KB', 'MB', 'GB', 'TB', 'PB', 'EB', 'ZB', 'YB')
    i = int(math.floor(math.log(bytes, 1024)))
    p = math.pow(1024, i)
    s = round(bytes / p, decimals)
    return f'{s} {size_name[i]}'