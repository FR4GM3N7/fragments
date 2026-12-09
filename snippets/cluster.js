import cluster from 'node:cluster';
import http from 'node:http';
import { availableParallelism } from 'node:os';
import process from 'node:process';

const numCPUs = availableParallelism();

if (cluster.isPrimary) {
  console.log(`[PRIMARY ${process.pid}] Spawning ${numCPUs} resilient workers...`);
  for (let i = 0; i < numCPUs; i++) cluster.fork();

  cluster.on('exit', (worker, code, signal) => {
    console.warn(`[WORKER ${worker.process.pid}] terminated (${signal || code}). Reviving node...`);
    cluster.fork();
  });
} else {
  http.createServer((req, res) => {
    res.writeHead(200, { 'Content-Type': 'application/json' });
    res.end(JSON.stringify({ status: 'ONLINE', worker: process.pid, timestamp: Date.now() }));
  }).listen(8080);
  console.log(`[WORKER ${process.pid}] Listening on :8080`);
}