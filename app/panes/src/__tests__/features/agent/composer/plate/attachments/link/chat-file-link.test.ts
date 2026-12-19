import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  chatFileHref,
  openChatFileLink,
<<<<<<< HEAD:app/panes/src/__tests__/features/agent/composer/plate/attachments/chat-file-link.test.ts
} from '@/features/agent/composer/plate/attachments/link/chat-file-link'
import { installPreviewOpener } from '@/features/editor/documents/open/open-preview'
import { toast } from '@/features/window/stores/notice/toast-store'
import { workspaceRef, type DocumentRef } from '@/lib/api/document/documents'
import { recordWorkspaceScope } from '@/lib/workspace/scope/workspace-scope'
import { useWorkspaceScopeStore } from '@/lib/workspace/scope/workspace-scope-store'
=======
} from '@/features/agent/composer/plate/attachments/link/chat-file-link'
import { installPreviewOpener } from '@/features/editor/documents/open/open-preview'
import { toast } from '@/features/window/stores/notice/toast-store'
import { workspaceRef, type DocumentRef } from '@/lib/api/document/documents'
import { recordWorkspaceScope } from '@/lib/workspace/scope/workspace-scope'
import { useWorkspaceScopeStore } from '@/lib/workspace/scope/workspace-scope-store'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/composer/plate/attachments/link/chat-file-link.test.ts
import { seedRepos, type Repo } from '@/__tests__/__fixtures__/sidebar-entities'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/remote-host'

const opened = vi.fn(async (_doc: DocumentRef) => {})

function workspaceOn(hostId: string) {
  resetHostWorld()
  if (hostId !== 'local') pairRemoteHost(hostId)
  loadProjects(projectOn('p1', hostId))
  if (hostId !== 'local') return
  seedRepos([
    {
      id: 'r1',
      defaultWorkspaceId: 'ws1',
      localPath: '/disk/repo',
      workspaces: [{ id: 'ws1', branch: 'ws1', localPath: '/disk/ws1' }],
    } as unknown as Repo,
  ])
}

beforeEach(() => {
  opened.mockClear()
  installPreviewOpener(opened)
  useWorkspaceScopeStore.setState(useWorkspaceScopeStore.getInitialState())
  recordWorkspaceScope({ projectId: 'p1', repoId: 'r1', wsId: 'ws1' })
})

afterEach(() => vi.restoreAllMocks())

describe('chatFileHref', () => {
  it.each([
    ['src/a.ts', 'src/a.ts'],
    ['/disk/ws1/a.ts', '/disk/ws1/a.ts'],
    ['#usage', '#usage'],
    ['https://example.com', undefined],
    ['//cdn.example.com/a.png', undefined],
    ['file:///disk/a.ts', undefined],
    ['javascript:alert(1)', undefined],
  ])('gives %s the href %s', (url, href) => {
    expect(chatFileHref(url)).toBe(href)
  })
})

describe('openChatFileLink', () => {
  const src = workspaceRef('ws1', 'src/a.ts')

  it.each([
    ['a workspace path', 'local', 'src/a.ts', src],
    ['a dotted path', 'local', './src/a.ts', src],
    ['a path that climbs back in', 'local', 'docs/../src/a.ts', src],
    ['a path that climbs past the root', 'local', '../src/a.ts', src],
    ['a line anchor', 'local', 'src/a.ts#L12', src],
    ['a line and column', 'local', 'src/a.ts:12:3', src],
    ['a line', 'local', 'src/a.ts:12', src],
    ['a query', 'local', 'src/a.ts?plain=1', src],
    ['an encoded space', 'local', 'src/a%20b.ts', workspaceRef('ws1', 'src/a b.ts')],
    ['an absolute path inside the workspace', 'local', '/disk/ws1/src/a.ts', src],
    ['a file URL', 'local', 'file:///disk/ws1/src/a%20b.ts', workspaceRef('ws1', 'src/a b.ts')],
    [
      'a path outside a local workspace',
      'local',
      '/etc/hosts',
      { authority: 'host', path: '/etc/hosts' },
    ],
    ['a path outside a remote workspace', 'host-1', '/etc/hosts', null],
    ['the workspace itself', 'local', '..', null],
    ['a link with a scheme', 'local', 'mailto:someone@example.com', null],
  ])('opens %s on %s as its document', (_name, hostId, href, doc) => {
    workspaceOn(hostId)
    const error = vi.spyOn(toast, 'error').mockReturnValue('')

    openChatFileLink(href, 'ws1')

    expect(opened.mock.calls).toEqual(doc ? [[doc]] : [])
    expect(error.mock.calls).toEqual(
      doc ? [] : [['Cannot open file', `${href} is outside this chat’s workspace.`]],
    )
  })

  it('opens nothing and says nothing for an in-page anchor', () => {
    workspaceOn('local')
    const error = vi.spyOn(toast, 'error').mockReturnValue('')

    openChatFileLink('#usage', 'ws1')

    expect(opened).not.toHaveBeenCalled()
    expect(error).not.toHaveBeenCalled()
  })
})
