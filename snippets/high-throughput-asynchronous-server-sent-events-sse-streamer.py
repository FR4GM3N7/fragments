import asyncio
import json
import time
from fastapi import FastAPI
from fastapi.responses import StreamingResponse

app = FastAPI(title="SculptCode Telemetry Stream")

async def event_generator():
    seq = 0
    while True:
        seq += 1
        payload = {
            "seq": seq,
            "timestamp": time.time(),
            "status": "NORMAL",
            "metrics": {"cpu_load": 0.14, "buffer_depth": 42}
        }
        yield f"event: telemetry\ndata: {json.dumps(payload)}\n\n"
        await asyncio.sleep(0.5)

@app.get("/api/v1/stream")
async def stream_telemetry():
    return StreamingResponse(event_generator(), media_type="text/event-stream")