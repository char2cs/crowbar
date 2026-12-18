import { LOCAL_HOST_ID } from '@/lib/ws/daemon/local-host-id'

const SCHEME = 'crowbar://'
const QUALIFIED = /^crowbar:\/\/([^/]*)([\s\S]*)$/
const SCHEME_LIKE = /^\s*crowbar:\/\//i
const DESKTOP_LOCAL_AUTHORITY = 'localhost'
const REMOTE_HOST_ID = /^[a-z0-9-]+$/

export interface HostPath {
  hostId: string
  path: string
}

function assertRemoteHostId(hostId: string): void {
  const reserved = hostId === DESKTOP_LOCAL_AUTHORITY || hostId === LOCAL_HOST_ID
  if (reserved || !REMOTE_HOST_ID.test(hostId)) throw new Error(`invalid host id "${hostId}"`)
}

function refuse(reason: string, value: string): never {
  throw new Error(`${reason}: "${value}"`)
}

function assertRemotePath(path: string): void {
  if (!path.startsWith('/')) refuse('host path must start with "/"', path)
  if (path.startsWith('//')) refuse('host path must not start with "//"', path)
}

export function qualify(hostId: string, path: string): string {
  if (hostId === LOCAL_HOST_ID) {
    if (SCHEME_LIKE.test(path)) refuse('local host path must not be qualified', path)
    return path
  }
  assertRemoteHostId(hostId)
  assertRemotePath(path)
  return `${SCHEME}${hostId}${path}`
}

export function splitHostPath(input: string): HostPath {
  if (SCHEME_LIKE.test(input) && !input.startsWith(SCHEME)) {
    refuse(`host path scheme must be exactly "${SCHEME}"`, input)
  }
  const match = QUALIFIED.exec(input)
  if (!match) return { hostId: LOCAL_HOST_ID, path: input }
  const [, authority, path] = match
  if (authority === DESKTOP_LOCAL_AUTHORITY) return { hostId: LOCAL_HOST_ID, path }
  assertRemoteHostId(authority)
  assertRemotePath(path)
  return { hostId: authority, path }
}
