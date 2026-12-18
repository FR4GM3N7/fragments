import hmac
import hashlib

def compute_sha256(data):
    return hashlib.sha256(data.encode()).hexdigest()

def verify_hmac(key, message, signature):
    return hmac.compare_digest(hmac.new(key.encode(), message.encode(), hashlib.sha256).hexdigest(), signature)

# Example usage
key = 'your_secret_key'
message = 'your_message'
signature = 'your_hmac_signature'

print('SHA-256:', compute_sha256(message))
print('HMAC Verified:', verify_hmac(key, message, signature))