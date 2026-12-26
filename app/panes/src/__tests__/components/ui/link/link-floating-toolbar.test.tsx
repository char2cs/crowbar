import { act, fireEvent, render, screen } from '@testing-library/react'
import { expect, it, vi } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { ChatLinkKit } from '@/features/agent/composer/plate/attachments/link/chat-link-kit'
import { expectLiteralText } from '@/__tests__/__fixtures__/settings/literal-text'

const opened = vi.hoisted(() => ({
  inDefault: vi.fn(() => Promise.resolve()),
  inTab: vi.fn(() => Promise.resolve()),
}))
vi.mock('@/lib/workspace/workspace-link', () => ({
  isWebLink: () => true,
  openWorkspaceLink: opened.inDefault,
  openWorkspaceLinkInBrowserTab: opened.inTab,
}))

const url = 'https://a.test/page'
const caret = { path: [0, 0, 0], offset: 2 }
const value = [{ type: 'p', children: [{ type: 'a', url, children: [{ text: 'a link' }] }] }]
const selection = { anchor: caret, focus: caret }
const editor = createPlateEditor({ plugins: ChatLinkKit, value, selection })

it('opens the link under the caret in a Crowbar browser tab, not in the webview', async () => {
  render(
    <Plate editor={editor}>
      <PlateContent aria-label="composer" />
    </Plate>,
  )
  act(() => screen.getByLabelText('composer').focus())
  expect(fireEvent.click(await screen.findByLabelText('Open link in a new tab'))).toBe(false)
  expect(opened.inTab).toHaveBeenCalledExactlyOnceWith(url, null)
  expect(opened.inDefault).not.toHaveBeenCalled()
})

it('takes a link’s address literally', async () => {
  render(
    <Plate editor={editor}>
      <PlateContent aria-label="composer" />
    </Plate>,
  )
  act(() => screen.getByLabelText('composer').focus())
  fireEvent.click(await screen.findByRole('button', { name: 'Edit link' }))
  ;(await screen.findAllByPlaceholderText('Paste link')).forEach(expectLiteralText)
})
