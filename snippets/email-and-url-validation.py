import re

def isValidEmail(email):
    pattern = r'^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$'
    return re.match(pattern, email) is not None

def isValidUrl(url):
    pattern = r'^https?://[a-zA-Z0-9.-]+(?:/[a-zA-Z0-9.-]*)*$'
    return re.match(pattern, url) is not None