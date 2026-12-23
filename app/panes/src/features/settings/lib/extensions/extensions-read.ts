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
  staged?: Staged
}

interface Staged {
  version?: string
  adds?: Named[]
  tools?: { name: string; description: string }[]
  grants?: string[]
  templates?: string[]
}

interface Declared {
  key: string
  section: string
  title: string
  description: string
  type: string
  default: unknown
  scope: string
}

interface Stored {
  key: string
  space?: string
  value: string
  reset?: boolean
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
  declared: Readonly<Record<string, Declared[]>>
  values: Stored[]
}

const get = <T>(hostId: string, path: string) => apiFetch<T>(path, undefined, undefined, hostId)

type Catalog = { extensions?: { id: string; name: string; settings?: Declared[] }[] }

export async function readExtensions(hostId: string): Promise<ExtensionsRead> {
  const [listed, grants, catalog, values] = await Promise.all([
    get<{ extensions?: ExtensionRecord[] }>(hostId, '/v1/extensions'),
    get<Grant[] | undefined>(hostId, '/v1/permissions'),
    get<Catalog>(hostId, '/v1/extensions/contributions'),
    get<Stored[] | undefined>(hostId, '/v1/settings'),
  ])
  const offered = catalog?.extensions ?? []
  return {
    records: listed?.extensions ?? [],
    grants: grants ?? [],
    names: Object.fromEntries(offered.map(({ id, name }) => [id, name] as const)),
    declared: Object.fromEntries(offered.map(({ id, settings }) => [id, settings ?? []] as const)),
    values: values ?? [],
  }
}
