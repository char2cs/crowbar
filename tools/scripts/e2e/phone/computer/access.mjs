import { daemonClient } from '../../lib/daemon.mjs'

const NAME = 'The runner'
const OWN_CERTIFICATE = { rejectUnauthorized: false }

export async function pairWith(origin, code) {
  const stranger = daemonClient(origin, { tls: OWN_CERTIFICATE })
  const { token, clientId } = await stranger.post('/v1/pair', {
    code,
    name: NAME,
  })
  const headers = { authorization: `Bearer ${token}` }
  return { clientId, access: { tls: OWN_CERTIFICATE, headers } }
}
