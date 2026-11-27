// Cliente da API pública do app. Nada aqui referencia rotas internas/debug —
// essas só existem no backend e são descobertas via source map vazado (ver lab).

export async function login(username, password) {
  const res = await fetch('/api/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password }),
  })
  return res.json()
}

export async function fetchData() {
  const res = await fetch('/api/data')
  return res.json()
}
