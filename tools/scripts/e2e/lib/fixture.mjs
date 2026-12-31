import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { STUB_PROVIDER_ID } from './stub-provider.mjs'
import { until } from './wait.mjs'

export async function createSpace(daemon, runDir, name) {
  const path = join(runDir, 'spaces', name)
  mkdirSync(path, { recursive: true })
  writeFileSync(join(path, 'README.md'), `# ${name}\n`)
  return (await daemon.post('/v1/spaces', { name, path })).id
}

export async function enableStubProviderAlone(daemon) {
  const providers = await until('the stub provider to be listed', async () => {
    const listed = await daemon.get('/v1/providers')
    return listed.some((p) => p.id === STUB_PROVIDER_ID) ? listed : null
  })
  await daemon.put('/v1/providers', {
    providers: providers.map((p) => ({
      id: p.id,
      disabled: p.id !== STUB_PROVIDER_ID,
      mcpDisabled: true,
    })),
  })
}

const threadPath = (thread) => `/v1/spaces/${thread.spaceId}/threads/${thread.id}`

export async function resumeThread(daemon, thread) {
  await daemon.post(`${threadPath(thread)}/resume`)
  const runnerId = await until(`thread ${thread.id} to have a live runner`, async () => {
    return (await daemon.get(threadPath(thread))).liveRunnerId || null
  })
  return { ...thread, runnerId }
}

export const tokenFile = (home, thread) => join(home, 'e2e-tokens', thread.runnerId)

export function postHook(daemon, token, thread, event, payload) {
  return daemon.call(
    'POST',
    `/v1/spaces/${thread.spaceId}/runners/${thread.runnerId}/hooks/${STUB_PROVIDER_ID}/${event}`,
    payload,
    { 'x-crowbar-runner-token': token },
  )
}

export async function hook(daemon, home, thread, event, payload) {
  const token = readFileSync(tokenFile(home, thread), 'utf8')
  return accepted(event, await postHook(daemon, token, thread, event, payload))
}

export function accepted(event, res) {
  if (res.status !== 200)
    throw new Error(`hook ${event} -> ${res.status}: ${res.text.slice(0, 200)}`)
  return res.text
}

export function askHook(daemon, home, thread, event, payload) {
  const token = readFileSync(tokenFile(home, thread), 'utf8')
  return postHook(daemon, token, thread, event, payload).catch((err) => ({
    status: 0,
    text: String(err),
  }))
}
