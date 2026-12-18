import time

def debounce(func, wait):
    def wrapper(*args, **kwargs):
        def call_it():
            func(*args, **kwargs)
        if hasattr(wrapper, 'timer'):
            wrapper.timer.cancel()
        wrapper.timer = threading.Timer(wait / 1000, call_it)
        wrapper.timer.start()
    return wrapper

# Example usage
@debounce(wait=300)
def handle_input(data):
    print(f'Input handled: {data}')

# Simulate input events
for i in range(5):
    handle_input(i)
    time.sleep(0.1)