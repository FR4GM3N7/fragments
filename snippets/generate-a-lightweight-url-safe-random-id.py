import base64
import os
def generateId(length=10):
    return base64.urlsafe_b64encode(os.urandom(length)).rstrip(b'=').decode('utf-8')