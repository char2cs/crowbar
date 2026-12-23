import { apiFetch } from '@/lib/api/fetch'

interface Named {
  kind: string
  title: string
}

interface ExtensionRecord {
  id: string
  desired: string
  state: string
  reason?: string
  version: string
  author: string
  stagedVersion?: string
  adds?: Named[]
  tools?: { name: string; description: string }[]
}

interface Grant {
  extension: string
  capability: string
  state: string
  basis?: string
  decidedAt?: string
}

export type ExtensionsRead = {
  records: ExtensionRecord[]
  grants: Grant[]
  names: Readonly<Record<string, string>>
}

const get = <T>(hostId: string, path: string) => apiFetch<T>(path, undefined, undefined, hostId)

export async function readExtensions(hostId: string): Promise<ExtensionsRead> {
  const [listed, grants, catalog] = await Promise.all([
    get<{ extensions?: ExtensionRecord[] }>(hostId, '/v1/extensions'),
    get<Grant[] | undefined>(hostId, '/v1/permissions'),
    get<{ extensions?: { id: string; name: string }[] }>(hostId, '/v1/extensions/contributions'),
  ])
  const named = (catalog?.extensions ?? []).map(({ id, name }) => [id, name] as const)
  return {
    records: listed?.extensions ?? [],
    grants: grants ?? [],
    names: Object.fromEntries(named),
  }
}
