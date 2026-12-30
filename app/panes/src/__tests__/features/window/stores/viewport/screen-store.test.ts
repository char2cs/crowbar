import { beforeEach, describe, expect, it } from 'vitest'
import { useScreenStore } from '@/features/window/stores/viewport/screen-store'

beforeEach(() => {
  useScreenStore.setState({ screen: 'chat', chatListOpen: false, filesOpen: false })
})

describe('useScreenStore', () => {
  it('starts on the chat with the chat list closed', () => {
    const { screen, chatListOpen } = useScreenStore.getState()
    expect(screen).toBe('chat')
    expect(chatListOpen).toBe(false)
  })

  it('pushes the IDE over the chat, and back returns to the chat', () => {
    useScreenStore.getState().open('ide')
    expect(useScreenStore.getState().screen).toBe('ide')
    useScreenStore.getState().back()
    expect(useScreenStore.getState().screen).toBe('chat')
  })

  it.each([
    ['closes the chat list when the IDE is pushed', true, false],
    ['leaves a closed chat list closed when the IDE is pushed', false, false],
  ])('%s', (_name, listOpen, expected) => {
    useScreenStore.getState().setChatListOpen(listOpen)
    useScreenStore.getState().open('ide')
    expect(useScreenStore.getState().chatListOpen).toBe(expected)
  })

  it('opens the IDE’s files over it, and back closes them first', () => {
    const screens = useScreenStore.getState()
    screens.open('ide')
    screens.setFilesOpen(true)
    expect(useScreenStore.getState().filesOpen).toBe(true)
    useScreenStore.getState().back()
    expect(useScreenStore.getState()).toMatchObject({ screen: 'ide', filesOpen: false })
    useScreenStore.getState().back()
    expect(useScreenStore.getState().screen).toBe('chat')
  })
})
