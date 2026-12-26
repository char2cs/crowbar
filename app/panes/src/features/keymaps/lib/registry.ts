import type { Command } from '@/features/keymaps/types/command/command'
import type { CommandCategory } from '@/features/keymaps/types/command/command-category'

export const PANE_NAVIGATE_LEFT = 'panes.navigateLeft'
export const PANE_NAVIGATE_RIGHT = 'panes.navigateRight'
export const PANE_NAVIGATE_UP = 'panes.navigateUp'
export const PANE_NAVIGATE_DOWN = 'panes.navigateDown'
export const TAB_NEW = 'tabs.new'
export const TAB_NEW_TERMINAL = 'tabs.newTerminal'
export const TAB_NEW_FILE = 'tabs.newFile'
export const TAB_OPEN_FILE = 'tabs.openFile'
export const AGENT_NEW_CHAT = 'agent.newChat'
export const AGENT_NEW_CHAT_TERMINAL = 'agent.newChatTerminal'
export const AGENT_CYCLE_PROVIDER = 'agent.cycleProvider'
export const TAB_REOPEN_CLOSED = 'tabs.reopenClosed'
export const TAB_CLOSE = 'tabs.closeActive'
export const BROWSER_TOGGLE_PICK = 'browser.togglePick'

export const AGENT_ZOOM_IN = 'agent.zoomIn'
export const AGENT_ZOOM_OUT = 'agent.zoomOut'
export const AGENT_ZOOM_RESET = 'agent.zoomReset'

const PANES: CommandCategory = 'Panes'
const TABS: CommandCategory = 'Tabs'
const CHATS: CommandCategory = 'Chats'
const EDITOR: CommandCategory = 'Editor'

const EDITOR_SAVE = 'editor.save'
const EDITOR_SAVE_ALL = 'editor.saveAll'

export const CATEGORY_ORDER: CommandCategory[] = ['Navigation', PANES, TABS, CHATS, EDITOR]

export const COMMANDS: Command[] = [
  {
    id: PANE_NAVIGATE_LEFT,
    label: 'Focus pane left',
    category: PANES,
    defaultChord: 'mod+alt+arrowleft',
    liveEditable: true,
  },
  {
    id: PANE_NAVIGATE_RIGHT,
    label: 'Focus pane right',
    category: PANES,
    defaultChord: 'mod+alt+arrowright',
    liveEditable: true,
  },
  {
    id: PANE_NAVIGATE_UP,
    label: 'Focus pane up',
    category: PANES,
    defaultChord: 'mod+alt+arrowup',
    liveEditable: true,
  },
  {
    id: PANE_NAVIGATE_DOWN,
    label: 'Focus pane down',
    category: PANES,
    defaultChord: 'mod+alt+arrowdown',
    liveEditable: true,
  },
  {
    id: TAB_NEW,
    label: 'New tab',
    category: TABS,
    defaultChord: 'mod+t',
    liveEditable: true,
  },
  {
    id: TAB_NEW_TERMINAL,
    label: 'New terminal tab',
    category: TABS,
    defaultChord: 'mod+j',
    liveEditable: true,
  },
  {
    id: AGENT_NEW_CHAT,
    label: 'New chat',
    category: TABS,
    defaultChord: 'mod+n',
    liveEditable: true,
  },
  {
    id: AGENT_NEW_CHAT_TERMINAL,
    label: 'New chat (Terminal)',
    category: TABS,
    defaultChord: 'mod+alt+n',
    liveEditable: true,
  },
  {
    id: TAB_NEW_FILE,
    label: 'New file',
    category: TABS,
    defaultChord: 'mod+shift+n',
    liveEditable: true,
  },
  {
    id: TAB_OPEN_FILE,
    label: 'Open file…',
    category: TABS,
    defaultChord: 'mod+o',
    liveEditable: true,
  },
  {
    id: AGENT_CYCLE_PROVIDER,
    label: 'Cycle chat provider',
    category: CHATS,
    defaultChord: '',
    liveEditable: true,
  },
  {
    id: TAB_REOPEN_CLOSED,
    label: 'Reopen last closed tab',
    category: TABS,
    defaultChord: 'mod+shift+t',
    liveEditable: true,
  },
  {
    id: TAB_CLOSE,
    label: 'Close active tab',
    category: TABS,
    defaultChord: 'mod+w',
    liveEditable: true,
  },
  {
    id: AGENT_ZOOM_IN,
    label: 'Zoom chat in',
    category: CHATS,
    defaultChord: 'mod+=',
    liveEditable: true,
  },
  {
    id: AGENT_ZOOM_OUT,
    label: 'Zoom chat out',
    category: CHATS,
    defaultChord: 'mod+-',
    liveEditable: true,
  },
  {
    id: AGENT_ZOOM_RESET,
    label: 'Reset chat zoom',
    category: CHATS,
    defaultChord: 'mod+0',
    liveEditable: true,
  },
  {
    id: EDITOR_SAVE,
    label: 'Save',
    category: EDITOR,
    defaultChord: 'mod+s',
    liveEditable: false,
  },
  {
    id: EDITOR_SAVE_ALL,
    label: 'Save all',
    category: EDITOR,
    defaultChord: 'mod+shift+s',
    liveEditable: false,
  },
  {
    id: BROWSER_TOGGLE_PICK,
    label: 'Pick element in browser tab',
    category: TABS,
    defaultChord: 'mod+shift+e',
    liveEditable: true,
  },
]

export function getCommand(id: string): Command | undefined {
  return COMMANDS.find((c) => c.id === id)
}
