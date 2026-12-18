import asyncio
import aiohttp

async def withTimeout(timeout, coro):
    try:
        return await asyncio.wait_for(coro, timeout)
    except asyncio.TimeoutError:
        raise Exception('Operation timed out')

async def fetch_with_timeout(url, timeout=5):
    async with aiohttp.ClientSession() as session:
        async with session.get(url) as response:
            return await response.text()

# Usage
async def main():
    try:
        result = await withTimeout(3, fetch_with_timeout('https://api.example.com/data'))
        print(result)
    except Exception as e:
        print(e)

asyncio.run(main())