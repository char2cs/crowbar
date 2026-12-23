import { act, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { newExtensionPage } from '@/features/extension-page/content/page-type'
import { ExtensionPage } from '@/features/extension-page/extension-page'
import { pageSpec } from '@/features/extension-page/offered-tabs'
import { useUIState } from '@/features/window/stores/ui-state-store'
import { resetEntities, seedHomeTree } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { gitExtension, reviewTab } from '@/__tests__/__fixtures__/extension-page/git-extension'

vi.mock('@tanstack/react-router', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@tanstack/react-router')>()),
  useNavigate: () => vi.fn(),
}))

const content = newExtensionPage(
  pageSpec({ extension: gitExtension(), tab: reviewTab }, { threadId: 't1', workspaceId: 'w1' }),
  'b1',
)
const mount = () => render(<ExtensionPage content={content} paneId="p" active />)

beforeEach(() => {
  resetEntities()
  seedHomeTree('p1', { chats: [{ id: 't1', repoId: '', title: 't1', order: 0 }] })
  extensionStore.setState(extensionStore.getInitialState(), true)
  useUIState.setState({ isSettingsOpen: false })
})

describe('ExtensionPage', () => {
  it('draws nothing until the host has said what it has, then frames the tab', () => {
    const { container } = mount()
    expect(container).toBeEmptyDOMElement()
    act(() => extensionStore.getState().keepContributions('local', [gitExtension()]))
    expect(screen.getByTitle('Branch review').getAttribute('src')).toContain(
      '/v1/ext/git/ui/index.html?t=ext.git.review',
    )
  })

  it('says a switched-off extension is off and opens Settings', () => {
    extensionStore.getState().keepContributions('local', [])
    const { container } = mount()
    expect(container.querySelector('iframe')).toBeNull()
    expect(screen.getByText('Git is off')).toBeInTheDocument()
    act(() => screen.getByRole('button', { name: 'Open Settings' }).click())
    expect(useUIState.getState()).toMatchObject({
      isSettingsOpen: true,
      settingsInitialTab: 'extensions',
    })
  })
})
