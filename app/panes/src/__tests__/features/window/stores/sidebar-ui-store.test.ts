import { waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { IDBFactory } from 'fake-indexeddb'
import { hydrateSidebarUi, useSidebarUiStore } from '@/features/window/stores/sidebar-ui-store'

const relaunch = async () => {
  useSidebarUiStore.setState(useSidebarUiStore.getInitialState(), true)
  await hydrateSidebarUi()
}

beforeEach(() => {
  vi.stubGlobal('indexedDB', new IDBFactory())
  useSidebarUiStore.setState(useSidebarUiStore.getInitialState(), true)
})

describe('sidebar UI store', () => {
  it('starts with every row open when nothing was saved', async () => {
    await relaunch()
    expect([...useSidebarUiStore.getState().collapsed]).toEqual([])
  })

  it('keeps folds, the chosen host and each host’s last space over a relaunch', async () => {
    const { toggleFold, setHostFilter, rememberHostProject } = useSidebarUiStore.getState()
    toggleFold('f1')
    toggleFold('f2')
    toggleFold('f2')
    setHostFilter('h1')
    rememberHostProject('h1', 'p2')

    await waitFor(async () => {
      await relaunch()
      const saved = useSidebarUiStore.getState()
      expect([...saved.collapsed]).toEqual(['f1'])
      expect(saved.hostFilter).toBe('h1')
      expect(saved.lastProjectByHost).toEqual({ h1: 'p2' })
    })
  })
})
