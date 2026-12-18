import re

def stripHtml(html):
    clean = re.compile('<.*?>')
    return re.sub(clean, '', html)