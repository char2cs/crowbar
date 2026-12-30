import { act } from '@testing-library/react'
import { vi } from 'vitest'
import type { ExtensionContribution } from '@/core/entities/extension/extension-contribution'
import type { PageOwner } from '@/features/extension-page/frame/session/page-owner'

export const reviewTab = {
  id: 'review',
  title: 'Branch review',
  icon: 'git-pull-request',
  entry: 'ui/index.html#review',
  when: ['thread'],
}

const command = (id: string, opens?: { ideTab: string; sidebar: string }) => ({
  id,
  title: id,
  when: [] as string[],
  keybinding: '',
  opens: opens && { modal: '', onClose: '', when: '', ...opens },
})

export const gitExtension = (
  ideTabs: ExtensionContribution['ideTabs'] = [
    reviewTab,
    { ...reviewTab, id: 'log', title: 'Log', entry: 'ui/log.html' },
  ],
): ExtensionContribution => ({
  id: 'git',
  name: 'Git',
  uiDigest: '',
  ideTabs,
  views: [],
  modals: [],
  flows: [],
  shortcuts: [],
  commands: [
    command('git.openLog', { ideTab: 'log', sidebar: '' }),
    command('git.showChanges', { ideTab: '', sidebar: 'changes' }),
    command('git.fetch'),
  ],
  actions: [],
  slots: [],
  folders: { owner: false, rename: '', icon: '', iconSources: [], remove: '' },
  settings: [],
  settingsPage: '',
})

export const gitOwner: PageOwner = {
  extensionId: 'git',
  typeId: 'ext.git.review',
  hostId: 'local',
  spaceId: 's1',
  threadId: 't1',
}

export const daemonAnswer = (status: number, body: unknown) =>
  Promise.resolve(
    new Response(JSON.stringify(body), {
      status,
      headers: { 'Content-Type': 'application/json' },
    }),
  )

export const actionAnswer = (then?: unknown, value = '') =>
  daemonAnswer(200, { success: true, data: { value, then } })

export function pageOf(frame: HTMLIFrameElement) {
  const page = frame.contentWindow!
  const posted = vi.spyOn(page, 'postMessage').mockImplementation(() => {})
  const sent = () =>
    posted.mock.calls.map(([text]) => JSON.parse(text as string) as Record<string, unknown>)
  const say = (body: object, source: Window | null = page) =>
    act(() => {
      const data = JSON.stringify({ sdk: 1, ...body })
      window.dispatchEvent(new MessageEvent('message', { data, source }))
    })
  const register = () => say({ kind: 'pane.register', typeId: 'ext.git.review' })
  return {
    posted,
    sent,
    say,
    register,
    of: (kind: string) => sent().filter((f) => f.kind === kind),
  }
}
