import { describe, it, expect } from 'vitest'
import {
  COMMANDS,
  getCommand,
  TAB_NEW,
  TAB_NEW_TERMINAL,
  TAB_NEW_FILE,
  TAB_OPEN_FILE,
  AGENT_NEW_CHAT,
  AGENT_CYCLE_PROVIDER,
  AGENT_ZOOM_IN,
  AGENT_ZOOM_OUT,
  AGENT_ZOOM_RESET,
  CATEGORY_ORDER,
  BROWSER_TOGGLE_PICK,
} from '@/features/keymaps/lib/registry'

describe('keymap registry — New Tab commands', () => {
  it.each([
    ['New Tab', TAB_NEW, 'mod+t'],
    ['New Terminal', TAB_NEW_TERMINAL, 'mod+j'],
    ['New Chat', AGENT_NEW_CHAT, 'mod+n'],
    ['New File', TAB_NEW_FILE, 'mod+shift+n'],
    ['Cycle chat provider', AGENT_CYCLE_PROVIDER, ''],
  ])('binds %s to its default chord', (_label, id, chord) => {
    expect(getCommand(id)?.defaultChord).toBe(chord)
  })

  it('binds Open file… to mod+o under Tabs', () => {
    expect(getCommand(TAB_OPEN_FILE)).toMatchObject({
      label: 'Open file…',
      category: 'Tabs',
      defaultChord: 'mod+o',
    })
  })

  it('advertises no split shortcut that would do nothing', () => {
    expect(COMMANDS.filter((c) => /split/i.test(c.label))).toEqual([])
  })

  it('offers no workspace switcher shortcut', () => {
    expect(COMMANDS.map((c) => c.label)).not.toContain('Open workspace switcher')
  })

  it('renders every category in use — CATEGORY_ORDER covers them all', () => {
    for (const command of COMMANDS) {
      expect(CATEGORY_ORDER).toContain(command.category)
    }
  })

  it('makes every tab and chat command live-editable', () => {
    for (const id of [
      TAB_NEW,
      TAB_NEW_TERMINAL,
      TAB_NEW_FILE,
      TAB_OPEN_FILE,
      AGENT_NEW_CHAT,
      AGENT_CYCLE_PROVIDER,
    ]) {
      expect(getCommand(id)?.liveEditable).toBe(true)
    }
  })

  it('has no duplicate default chords', () => {
    const chords = COMMANDS.map((c) => c.defaultChord)
    expect(new Set(chords).size).toBe(chords.length)
  })
})

describe('keymap registry — chat zoom commands', () => {
  it.each([
    ['in', AGENT_ZOOM_IN, 'mod+='],
    ['out', AGENT_ZOOM_OUT, 'mod+-'],
    ['reset', AGENT_ZOOM_RESET, 'mod+0'],
  ])('files zoom %s under Chats, live-editable, on its chord', (_label, id, chord) => {
    expect(getCommand(id)).toMatchObject({
      defaultChord: chord,
      category: 'Chats',
      liveEditable: true,
    })
  })
})

describe('keymap registry — browser pick', () => {
  it('registers the pick toggle as a live-editable Tabs command on its own chord', () => {
    const command = getCommand(BROWSER_TOGGLE_PICK)
    expect(command).toMatchObject({ category: 'Tabs', liveEditable: true })
    expect(COMMANDS.filter((c) => c.defaultChord === command?.defaultChord)).toHaveLength(1)
  })
})
