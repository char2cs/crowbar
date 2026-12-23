import { deferred } from '@/__tests__/__fixtures__/deferred'

export const extensionRecord = (id: string, patch: Record<string, unknown> = {}) => ({
  id,
  desired: 'disabled',
  state: 'off',
  version: '1.0.0',
  author: 'Ada',
  adds: [{ kind: 'ide-tab', title: 'Review' }],
  tools: [{ name: 'run', description: 'Run one' }],
  ...patch,
})

export const grantOf = (extension: string, capability: string, state = 'needs-approval') => ({
  extension,
  capability,
  state,
})

export class ExtensionDaemon {
  records = [extensionRecord('git')]
  grants = [grantOf('git', 'process:git')]
  names: { id: string; name: string; settings?: unknown[] }[] = [{ id: 'git', name: 'Git' }]
  stored: { key: string; space?: string; value: string }[] = []
  writes: { path: string; method: string; body?: unknown; hostId?: string }[] = []
  reads: string[] = []
  held: ReturnType<typeof deferred<void>>[] = []
  down = false

  readonly fetch = async (
    path: string,
    init?: RequestInit,
    _retry?: unknown,
    hostId?: string,
  ): Promise<unknown> => {
    if (!init) return this.read(path, hostId)
    const body = typeof init.body === 'string' ? (JSON.parse(init.body) as unknown) : undefined
    this.writes.push({ path, method: init.method ?? 'GET', body, hostId })
    const answer = deferred<void>()
    this.held.push(answer)
    return answer.promise
  }

  private read(path: string, hostId?: string): unknown {
    this.reads.push(`${hostId} ${path}`)
    if (this.down) throw new Error('unreachable')
    if (path === '/v1/permissions') return structuredClone(this.grants)
    if (path === '/v1/settings') return structuredClone(this.stored)
    if (path === '/v1/extensions') return { extensions: structuredClone(this.records) }
    return { extensions: this.names }
  }
}
