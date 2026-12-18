import time

def throttle(func, wait):
    def wrapper(*args, **kwargs):
        nonlocal last_time
        current_time = time.time()
        if current_time - last_time >= wait / 1000:
            func(*args, **kwargs)
            last_time = current_time
    last_time = 0
    return wrapper

# Example usage
@throttle(wait=200)
def handle_scroll(event):
    print('Scroll event handled')

# Simulate scroll events
for _ in range(10):
    handle_scroll(None)
    time.sleep(0.1)