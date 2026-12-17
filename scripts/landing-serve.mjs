#!/usr/bin/env node
// Serves packages/landing as GitHub Pages would: files are read on every request, so a reload shows the last edit.
import { readFile } from 'node:fs/promises';
import { createServer } from 'node:http';
import { dirname, extname, join, normalize } from 'node:path';
import { fileURLToPath } from 'node:url';

const site = join(dirname(fileURLToPath(import.meta.url)), '..', 'packages/landing');
const port = Number(process.env.PORT ?? 8090);
const types = {
    '.html': 'text/html; charset=utf-8',
    '.css': 'text/css; charset=utf-8',
    '.svg': 'image/svg+xml',
    '.png': 'image/png',
    '.woff2': 'font/woff2',
    '.txt': 'text/plain; charset=utf-8',
    '.xml': 'application/xml'
};

createServer(async (req, res) => {
    // Prefixed rather than resolved against a base: a path such as "//" would read as a host and crash the server.
    const path = new URL(`http://localhost${req.url ?? '/'}`).pathname;
    // normalize() strips "..": a request cannot read outside the site folder.
    const file = join(site, normalize(path.endsWith('/') ? `${path}index.html` : path));
    try {
        const body = await readFile(file);
        res.writeHead(200, { 'content-type': types[extname(file)] ?? 'application/octet-stream' }).end(body);
    } catch {
        res.writeHead(404).end();
    }
})
    // Local only: the preview must not be exposed on the network.
    .listen(port, '127.0.0.1', () => console.log(`Landing: http://localhost:${port}`));
