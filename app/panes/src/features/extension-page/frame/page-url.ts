import { apiBaseFor } from '@/lib/api/fetch'

const BUNDLE_DIR = /^\/?(ui\/)?/

export interface PageAddress {
  hostId: string
  extensionId: string
  typeId: string
  entry: string
}

export function pageUrl({ hostId, extensionId, typeId, entry }: PageAddress): string {
  const [page = '', fragment] = entry.replace(BUNDLE_DIR, '').split('#', 2)
  const joint = page.includes('?') ? '&' : '?'
  const path = `/v1/ext/${encodeURIComponent(extensionId)}/ui/${page}${joint}t=${typeId}`
  return `${apiBaseFor(hostId)}${path}${fragment === undefined ? '' : `#${fragment}`}`
}
