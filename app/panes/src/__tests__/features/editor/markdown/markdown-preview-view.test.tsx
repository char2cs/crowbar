import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const { openPreview, exists, openWorkspaceLinkInBrowserTab } = vi.hoisted(() => ({
  openPreview: vi.fn(async () => {}),
  exists: vi.fn(),
  openWorkspaceLinkInBrowserTab: vi.fn(async () => {}),
}))
vi.mock('@/features/editor/documents/open/open-preview', () => ({ openPreview }))
vi.mock('@/features/file-system/directory/platform', () => ({ exists }))
vi.mock('@/lib/workspace/workspace-link', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/workspace/workspace-link')>()),
  openWorkspaceLinkInBrowserTab,
}))

import { MarkdownPreviewView } from '@/features/editor/markdown/markdown-preview-view'
import { toastManager } from '@/lib/interaction/toast-manager'
import { workspaceRef } from '@/lib/api/document/documents'

const DOC = workspaceRef('ws-1', 'docs/index.md')

function view(content: string, doc = DOC) {
  return render(<MarkdownPreviewView doc={doc} content={content} scrollKey={null} />)
}

beforeEach(() => {
  vi.clearAllMocks()
})

describe('MarkdownPreviewView', () => {
  it('renders the body and hides the frontmatter', async () => {
    view('---\ntitle: Secret\n---\n\n# Heading\n')
    expect(await screen.findByRole('heading', { name: 'Heading' })).toBeInTheDocument()
    expect(screen.queryByText(/Secret/)).toBeNull()
  })

  it('renders nothing for an empty body', () => {
    const { container } = view('')
    expect(container.querySelector('.markdown-content')?.childElementCount).toBe(0)
  })

  it.each([['https://example.com/x'], ['mailto:a@b.c']])(
    'opens %s in a browser tab',
    async (href) => {
      view(`[go](${href})\n`)
      await userEvent.click(await screen.findByText('go'))
      expect(openWorkspaceLinkInBrowserTab).toHaveBeenCalledWith(href, 'ws-1')
    },
  )

  it('opens an existing relative document next to the source', async () => {
    exists.mockResolvedValue(true)
    view('[go](other.md)\n')
    await userEvent.click(await screen.findByText('go'))
    expect(exists).toHaveBeenCalledWith('ws-1', 'docs/other.md')
    expect(openPreview).toHaveBeenCalledWith(workspaceRef('ws-1', 'docs/other.md'))
  })

  it('appends .md when only that file exists', async () => {
    exists.mockImplementation(async (_ws: string, path: string) => path.endsWith('.md'))
    view('[go](other)\n')
    await userEvent.click(await screen.findByText('go'))
    expect(openPreview).toHaveBeenCalledWith(workspaceRef('ws-1', 'docs/other.md'))
  })

  it('opens nothing when the target does not exist', async () => {
    exists.mockResolvedValue(false)
    view('[go](missing.md)\n')
    await userEvent.click(await screen.findByText('go'))
    expect(exists).toHaveBeenCalledTimes(1)
    expect(openPreview).not.toHaveBeenCalled()
  })

  it('opens a relative link of a host document without checking the workspace', async () => {
    view('[go](other.md)\n', { authority: 'host', path: '/home/u/index.md' })
    await userEvent.click(await screen.findByText('go'))
    expect(exists).not.toHaveBeenCalled()
    expect(openPreview).toHaveBeenCalledWith({ authority: 'host', path: '/home/u/other.md' })
  })

  it('says so when an external link cannot be opened', async () => {
    const toast = vi.spyOn(toastManager, 'add')
    const open = vi.spyOn(window, 'open').mockImplementation(() => {
      throw new SyntaxError('invalid URL')
    })
    view('[go](https://a.example:99999/)\n')
    await userEvent.click(await screen.findByText('go'))
    await vi.waitFor(() =>
      expect(toast).toHaveBeenCalledWith(
        expect.objectContaining({ type: 'error', title: 'Failed to open link' }),
      ),
    )
    open.mockRestore()
    toast.mockRestore()
  })
})
