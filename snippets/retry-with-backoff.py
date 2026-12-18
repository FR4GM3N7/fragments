import asyncio

async def retry_with_backoff(func, max_retries=3, initial_delay=1):
    for attempt in range(max_retries + 1):
        try:
            return await func()
        except Exception as e:
            if attempt == max_retries:
                raise e
            delay = initial_delay * (2 ** attempt)
            await asyncio.sleep(delay)

# Example usage
async def fetch_data():
    # Simulate a failing fetch
    raise Exception('Failed to fetch data')

async def main():
    try:
        result = await retry_with_backoff(fetch_data)
        print(result)
    except Exception as e:
        print(e)

asyncio.run(main())