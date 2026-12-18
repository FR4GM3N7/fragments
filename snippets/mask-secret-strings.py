def mask_secret(secret, visible_chars=2):
    if len(secret) <= visible_chars * 2:
        return secret
    return secret[:visible_chars] + '*' * (len(secret) - visible_chars * 2) + secret[-visible_chars:]