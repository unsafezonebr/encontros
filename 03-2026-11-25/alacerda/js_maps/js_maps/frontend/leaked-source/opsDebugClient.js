// src/internal/opsDebugClient.js
//
// Cliente interno usado pelo time de Ops para checar conectividade de hosts
// a partir do backend, direto do painel administrativo.
//
// TODO: remover este módulo antes de ir para produção — ficou aqui por
// engano numa branch de feature e não devia ter sido empacotado.
//
// Uso (painel interno, não exposto ao público):
//   await opsDebugPing('10.0.0.5')

export const ADMIN_DEBUG_TOKEN = 'a3f9c1e7b2d84f0a9e2c7b1d6a4f8c3e'
export const OPS_DEBUG_ENDPOINT = '/api/_internal/debug/ping'

export async function opsDebugPing(host) {
  const res = await fetch(OPS_DEBUG_ENDPOINT, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'X-Admin-Token': ADMIN_DEBUG_TOKEN,
    },
    body: JSON.stringify({ host }),
  })
  return res.json()
}
