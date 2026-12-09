import asyncio
from collections import deque

class AsyncRateLimiter:
    def __init__(self, max_calls, period):
        self.max_calls = max_calls
        self.period = period
        self.queue = deque()

    async def __aenter__(self):
        while len(self.queue) > 0 and self.queue[0] < time.time() - self.period:
            self.queue.popleft()
        if len(self.queue) >= self.max_calls:
            await asyncio.sleep(self.queue[0] + self.period - time.time())
        self.queue.append(time.time())
        return self

    async def __aexit__(self, exc_type, exc, tb):
        pass

async def example_usage():
    limiter = AsyncRateLimiter(max_calls=5, period=1)
    for i in range(10):
        async with limiter:
            print(f'Call {i+1} made at {time.time()}')

asyncio.run(example_usage())