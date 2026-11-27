#!/usr/bin/env node
// Roda depois de `vite build`. Simula um bug real e documentado de sourcemap
// "stale"/residual: injeta em todo .js.map de dist/assets/ uma entrada extra
// em `sources` + `sourcesContent` apontando para um arquivo que NUNCA fez
// parte do bundle compilado (frontend/leaked-source/opsDebugClient.js, fora
// da árvore que o Vite lê). O array `mappings` não é tocado, então o restante
// do source map continua 100% válido para o código real.
import { readFileSync, writeFileSync, readdirSync } from 'node:fs'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = dirname(fileURLToPath(import.meta.url))
const distAssets = join(__dirname, '..', 'dist', 'assets')
const fakeContent = readFileSync(
  join(__dirname, '..', 'leaked-source', 'opsDebugClient.js'),
  'utf8',
)
const FAKE_SOURCE_NAME = '../../src/internal/opsDebugClient.js'

const mapFiles = readdirSync(distAssets).filter((f) => f.endsWith('.js.map'))
if (mapFiles.length === 0) {
  console.error('[inject-fake-leak] nenhum .js.map em dist/assets — build falhou?')
  process.exit(1)
}

for (const file of mapFiles) {
  const mapPath = join(distAssets, file)
  const map = JSON.parse(readFileSync(mapPath, 'utf8'))

  if (map.sources.includes(FAKE_SOURCE_NAME)) continue // idempotente

  map.sourcesContent ??= map.sources.map(() => null)
  map.sources.push(FAKE_SOURCE_NAME)
  map.sourcesContent.push(fakeContent)
  // 'mappings' intocado de propósito: nenhum segmento VLQ aponta para o novo
  // índice, então o resto do source map continua válido para debugar o app real.

  writeFileSync(mapPath, JSON.stringify(map))
  console.log(`[inject-fake-leak] ${file}: +1 source residual (${FAKE_SOURCE_NAME})`)
}
