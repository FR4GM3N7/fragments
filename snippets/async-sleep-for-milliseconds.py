import asyncio

async def sleep_ms(ms):
    await asyncio.sleep(ms / 1000)

async def main():
    print('Start')
    await sleep_ms(1500)
    print('End')

asyncio.run(main())