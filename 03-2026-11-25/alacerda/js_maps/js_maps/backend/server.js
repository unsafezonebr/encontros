import express from 'express'
import { exec } from 'node:child_process'

const app = express()
app.use(express.json())

// Precisa bater com ADMIN_DEBUG_TOKEN em frontend/leaked-source/opsDebugClient.js.
// Duplicado literalmente (não centralizado) de propósito: é exatamente essa
// duplicação manual de segredo hardcoded que causa esse tipo de incidente real.
const ADMIN_DEBUG_TOKEN = 'a3f9c1e7b2d84f0a9e2c7b1d6a4f8c3e'

app.post('/api/login', (req, res) => {
  const { username, password } = req.body ?? {}
  if (username === 'demo' && password === 'demo123') {
    return res.json({ ok: true, user: { username } })
  }
  res.status(401).json({ ok: false, error: 'credenciais inválidas' })
})

app.get('/api/data', (_req, res) => {
  res.json({
    items: [
      { id: 1, label: 'Widget A' },
      { id: 2, label: 'Widget B' },
    ],
  })
})

// Ferramenta interna de diagnóstico de rede do time de Ops — nunca referenciada
// pelo frontend real, só existe para quem ler o sourcesContent vazado no .map.
// Vulnerabilidade: command injection clássico. `host` é concatenado direto
// num comando de shell, sem sanitização e sem execFile/array de argumentos.
app.post('/api/_internal/debug/ping', (req, res) => {
  if (req.get('X-Admin-Token') !== ADMIN_DEBUG_TOKEN) {
    return res.status(404).send('Not found') // 404, não 401/403: não revela que a rota existe
  }
  const { host } = req.body ?? {}
  if (typeof host !== 'string' || !host.trim()) {
    return res.status(400).json({ error: 'host obrigatório' })
  }
  // ponytail: sem sanitização por design — este é o bug que o lab demonstra.
  // Correção real: execFile('ping', ['-c', '3', host], ...) + validar host
  // contra uma allowlist de IP/hostname antes de qualquer exec.
  exec(`ping -c 3 ${host}`, { timeout: 5000 }, (err, stdout, stderr) => {
    res.json({ stdout, stderr, code: err?.code ?? 0 })
  })
})

app.listen(3000, () => console.log('backend ouvindo em :3000'))
