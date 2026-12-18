import { fireEvent, render, screen } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { LinkKit } from '@/components/editor/plugins/inline/link-kit'

const openWorkspaceLinkInBrowserTab = vi.hoisted(() => vi.fn(async () => {}))

vi.mock('@/lib/workspace/workspace-link', () => ({
  openWorkspaceLink: vi.fn(async () => {}),
  openWorkspaceLinkInBrowserTab,
}))

afterEach(() => vi.clearAllMocks())

const documentWith = (url: string) => [
  {
    type: 'p',
    children: [{ text: '' }, { type: 'a', url, children: [{ text: 'docs' }] }, { text: '' }],
  },
]

function renderLink(url: string) {
  const editor = createPlateEditor({
    plugins: LinkKit,
    value: documentWith(url),
  })
  render(
    <Plate editor={editor}>
      <PlateContent />
    </Plate>,
  )
  return screen.getByText('docs').closest('a')
}

it.each([
  ['https://example.com/docs', 'https://example.com/docs'],
  ['mailto:someone@example.com', 'mailto:someone@example.com'],
])('draws %s as an anchor pointing at it', (url, href) => {
  expect(renderLink(url)).toHaveAttribute('href', href)
})

it('drops a script link instead of linking it', () => {
  expect(renderLink('javascript:alert(1)')?.getAttribute('href') ?? null).toBeNull()
})

it('opens an external link in a browser tab on click', () => {
  fireEvent.click(renderLink('https://example.com/docs') as HTMLElement)
  expect(openWorkspaceLinkInBrowserTab).toHaveBeenCalledWith('https://example.com/docs', null)
})
