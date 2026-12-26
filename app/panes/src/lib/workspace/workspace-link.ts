import { openExternalUrl } from '@/lib/native/external-open'
import { resolvedHostOf } from '@/lib/host/host-resolve'
import { LOCAL_HOST_ID } from '@/lib/ws/daemon/local-host-id'
import { postShellFrame } from '@/sdk/shell/post-shell-frame'

const LOOPBACK_ALTERNATIVES = [
  'localhost',
  '.+\\.localhost',
  '127(?:\\.\\d{1,3}){3}',
  '0\\.0\\.0\\.0',
  '\\[::1?\\]',
  '\\[::ffff:7f[0-9a-f]{2}:[0-9a-f]{1,4}\\]',
]
const LOOPBACK_HOSTNAME = new RegExp(`^(?:${LOOPBACK_ALTERNATIVES.join('|')})\\.?$`, 'i')

function isLoopbackUrl(url: string): boolean {
  try {
    return LOOPBACK_HOSTNAME.test(new URL(url, 'http://relative.invalid').hostname)
  } catch {
    return false
  }
}

function webUrl(link: string): string {
  return link.startsWith('//') ? `https:${link}` : link
}

type RemoteLoopbackNotice = (hostId: string | null) => void

class RemoteLoopbackNotifier {
  private notice: RemoteLoopbackNotice | null = null

  listen(notice: RemoteLoopbackNotice): void {
    this.notice = notice
  }

  refused(hostId: string | null): void {
    this.notice?.(hostId)
  }
}

const remoteLoopbackNotifier = new RemoteLoopbackNotifier()

export function onRemoteLoopbackRefused(notice: RemoteLoopbackNotice): void {
  remoteLoopbackNotifier.listen(notice)
}

export function refuseRemoteLoopback(link: string, wsId: string | null): boolean {
  if (wsId === null || !isLoopbackUrl(webUrl(link))) return false
  const hostId = resolvedHostOf({ wsId })
  if (hostId === LOCAL_HOST_ID) return false
  remoteLoopbackNotifier.refused(hostId)
  return true
}

export async function openWorkspaceLink(link: string, wsId: string | null): Promise<void> {
  if (refuseRemoteLoopback(link, wsId)) return
  await openExternalUrl(webUrl(link))
}

const WEB_LINK = /^(?:https?:)?\/\//i

export function isWebLink(link: string): boolean {
  return WEB_LINK.test(link)
}

export async function openWorkspaceLinkInBrowserTab(
  link: string,
  wsId: string | null,
): Promise<void> {
  if (!isWebLink(link)) return openWorkspaceLink(link, wsId)
  if (refuseRemoteLoopback(link, wsId)) return
  const url = webUrl(link)
  if (postShellFrame({ kind: 'pane.open', typeId: 'core.browser', params: {}, url })) return
  await openExternalUrl(url)
}
