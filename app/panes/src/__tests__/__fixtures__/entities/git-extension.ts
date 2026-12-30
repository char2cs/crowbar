import type { ExtensionContribution } from '@/core/entities/extension/extension-contribution'

type Action = ExtensionContribution['actions'][number]

const action = (over: Partial<Action> & { id: string; label: string }): Action => ({
  surface: 'row',
  placement: 'hover',
  icon: '',
  tooltip: '',
  order: '',
  parent: '',
  on: 'stated',
  hold: false,
  retry: false,
  ...over,
})

const opens = (over: Partial<NonNullable<Action['opens']>>): NonNullable<Action['opens']> => ({
  modal: '',
  onClose: '',
  when: '',
  ideTab: '',
  sidebar: '',
  ...over,
})

export const git: ExtensionContribution = {
  id: 'git',
  name: 'Git',
  uiDigest: '',
  ideTabs: [],
  views: [],
  modals: [
    {
      id: 'discard',
      title: 'Discard worktree',
      entry: 'ui/index.html#discard',
      size: 'small',
      params: ['folder'],
    },
    {
      id: 'remove-repo',
      title: 'Delete repository',
      entry: 'ui/index.html#remove-repo',
      size: 'small',
      params: ['folder'],
    },
  ],
  commands: [],
  flows: [],
  shortcuts: [],
  slots: [],
  folders: { owner: true, rename: 'git.rename', icon: '', iconSources: [], remove: 'git.remove' },
  settings: [],
  settingsPage: '',
  actions: [
    action({
      id: 'git.detach',
      label: 'Detach',
      icon: 'link-break',
      confirm: {
        title: 'Detach to manage {branch}',
        body: '{checkout} will move to a detached HEAD.',
        confirmLabel: 'Detach',
        destructive: false,
      },
    }),
    action({ id: 'git.retry', label: 'Retry', icon: 'arrow-clockwise', retry: true }),
    action({
      id: 'git.discard',
      label: 'Discard…',
      icon: 'x',
      hold: true,
      opens: opens({ modal: 'discard', onClose: 'git.discard-done', when: 'work-at-risk' }),
    }),
    action({
      id: 'git.import',
      label: 'Import',
      icon: 'download-simple',
      opens: opens({ newThread: { mode: 'import' } }),
    }),
    action({ id: 'git.lock', label: 'Lock', icon: 'lock', placement: 'menu' }),
    action({ id: 'git.unlock', label: 'Unlock', icon: 'lock-open', placement: 'menu' }),
    action({
      id: 'git.import-branches',
      label: 'Import branches',
      icon: 'download-simple',
      placement: 'menu',
      opens: opens({ newThread: { mode: 'import' } }),
    }),
    action({
      id: 'git.remove',
      label: 'Delete Repo',
      icon: 'trash',
      placement: 'menu',
      hold: true,
      opens: opens({ modal: 'remove-repo', onClose: 'git.remove-done' }),
    }),
    action({
      id: 'git.add-repo',
      label: 'Import a Repo…',
      surface: 'space',
      placement: 'menu',
      on: 'always',
    }),
  ],
}

export function pushed(states: readonly object[], owner = 'git') {
  return [{ owner, surface: 'row.actions', kind: 'actions' as const, data: states }]
}
