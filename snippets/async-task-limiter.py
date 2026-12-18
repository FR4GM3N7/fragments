import asyncio

async def pLimit(tasks, max_concurrency):
    semaphore = asyncio.Semaphore(max_concurrency)
    async def semaphore_task(task):
        async with semaphore:
            return await task()
    return await asyncio.gather(*(semaphore_task(task) for task in tasks))