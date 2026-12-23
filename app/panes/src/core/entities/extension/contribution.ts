interface Opens {
  modal: string
  onClose: string
  when: string
  newThread?: { mode: string }
  ideTab: string
  sidebar: string
}

interface Action {
  id: string
  surface: string
  placement: string
  label: string
  icon: string
  tooltip: string
  order: string
  parent: string
  on: string
  input?: { title: string; submit: string }
  hold: boolean
  retry: boolean
  opens?: Opens
  confirm?: { title: string; body: string; confirmLabel: string; destructive: boolean }
}

interface Folders {
  owner: boolean
  rename: string
  icon: string
  iconSources: { id: string; label: string; icon: string }[]
  remove: string
}

export interface ExtensionContribution {
  id: string
  name: string
  uiDigest: string
  ideTabs: { id: string; title: string; icon: string; entry: string; when: string }[]
  views: { id: string; entry: string; for: string }[]
  modals: { id: string; title: string; entry: string; size: string; params: string[] }[]
  commands: { id: string; title: string; when: string; keybinding: string; opens?: Opens }[]
  actions: Action[]
  slots: string[]
  folders: Folders
  settings: {
    key: string
    section: string
    title: string
    description: string
    type: string
    default: unknown
    scope: string
  }[]
  settingsPage: string
}

export interface ContributionCatalogue {
  cursor: number
  extensions: ExtensionContribution[]
}
