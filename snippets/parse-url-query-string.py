import urllib.parse

def getQueryParams(query_string):
    return dict(urllib.parse.parse_qsl(query_string))