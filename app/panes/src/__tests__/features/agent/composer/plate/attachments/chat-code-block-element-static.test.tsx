import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/markdown-message-static'
import * as ExcalidrawPreviewModule from '@/features/agent/composer/plate/attachments/excalidraw-preview'

vi.mock(
  '@/features/agent/composer/plate/attachments/excalidraw-preview',
  async (importOriginal) => {
    const actual =
      await importOriginal<
        typeof import('@/features/agent/composer/plate/attachments/excalidraw-preview')
      >()
    return { ...actual, ExcalidrawPreview: vi.fn(actual.ExcalidrawPreview) }
  },
)

vi.mock('@excalidraw/excalidraw', () => ({
  restore: (scene: unknown) => scene,
  exportToSvg: async () => document.createElementNS('http://www.w3.org/2000/svg', 'svg'),
}))

const SCENE = JSON.stringify({ elements: [{ type: 'rectangle' }], appState: {} })
const FENCE = '```'
const PNG = '![diagram](chats/c1/attachments/diagram.png)'

function lastPreviewProps() {
  return vi.mocked(ExcalidrawPreviewModule.ExcalidrawPreview).mock.calls.at(-1)?.[0]
}

describe('ChatCodeBlockElementStatic', () => {
  it.each([
    {
      name: 'a bare text-attachment fence with no id',
      md: `${FENCE}text-attachment\njust discussing the feature\n${FENCE}`,
      text: 'just discussing the feature',
    },
    {
      name: 'an excalidraw fence whose content is not valid scene JSON',
      md: `${FENCE}excalidraw:AbC123xy\nnot json\n${FENCE}`,
      text: 'not json',
    },
    {
      name: 'a bare excalidraw fence whose content is not valid scene JSON',
      md: `${FENCE}excalidraw\nnot json\n${FENCE}`,
      text: 'not json',
    },
  ])('renders a plain code block for $name', ({ md, text }) => {
    render(<MarkdownMessageStatic>{md}</MarkdownMessageStatic>)
    expect(screen.getByText(text)).toBeInTheDocument()
    expect(screen.queryByText(/pasted text/i)).toBeNull()
    expect(screen.queryByText(/excalidraw diagram/i)).toBeNull()
  })

  it('renders a plain code block for an unrelated language tag', () => {
    render(<MarkdownMessageStatic>{`${FENCE}go\nfunc main() {}\n${FENCE}`}</MarkdownMessageStatic>)
    expect(document.querySelector('pre')?.textContent).toContain('func main')
    expect(screen.queryByText(/pasted text/i)).toBeNull()
    expect(screen.queryByText(/excalidraw diagram/i)).toBeNull()
  })

  it('renders a pill for a fence with a valid id, keeping the raw text mounted but hidden', () => {
    render(
      <MarkdownMessageStatic>
        {`${FENCE}text-attachment:AbC123xy\nsome long pasted text\n${FENCE}`}
      </MarkdownMessageStatic>,
    )
    expect(screen.getByRole('button', { name: /pasted text/i })).toBeInTheDocument()
    expect(screen.getByText('some long pasted text').closest('.hidden')).not.toBeNull()
  })

  it.each([
    { name: 'an id', lang: 'excalidraw:AbC123xy' },
    { name: 'no id (agent-authored output)', lang: 'excalidraw' },
  ])('renders a diagram preview for a valid excalidraw fence with $name', ({ lang }) => {
    render(<MarkdownMessageStatic>{`${FENCE}${lang}\n${SCENE}\n${FENCE}`}</MarkdownMessageStatic>)
    expect(screen.getByText(/excalidraw diagram/i)).toBeInTheDocument()
    expect(screen.getByText(SCENE).closest('.hidden')).not.toBeNull()
  })

  it.each([
    {
      name: 'a following img node',
      tail: `\n\n${PNG}`,
      pngRef: 'chats/c1/attachments/diagram.png',
    },
    {
      name: 'a following node that is not an img',
      tail: '\n\nSome other paragraph.',
      pngRef: undefined,
    },
    { name: 'no following node', tail: '', pngRef: undefined },
  ])('threads the pngRef from $name to ExcalidrawPreview', ({ tail, pngRef }) => {
    render(
      <MarkdownMessageStatic>
        {`${FENCE}excalidraw:AbC123xy\n${SCENE}\n${FENCE}${tail}`}
      </MarkdownMessageStatic>,
    )
    expect(lastPreviewProps()).toMatchObject({ pngRef })
  })

  it.each([
    {
      name: 'the excalidraw PNG sibling is not also rendered as an image',
      md: `${FENCE}excalidraw:AbC123xy\n${SCENE}\n${FENCE}\n\n${PNG}`,
      images: 0,
    },
    {
      name: 'an ordinary image renders normally',
      md: '![a photo](https://example.com/photo.png)',
      images: 1,
    },
    {
      name: 'an image after an excalidraw fence that is not a valid scene renders normally',
      md: `${FENCE}excalidraw:AbC123xy\nnot json\n${FENCE}\n\n${PNG}`,
      images: 1,
    },
  ])('$name', ({ md, images }) => {
    render(<MarkdownMessageStatic>{md}</MarkdownMessageStatic>)
    expect(document.querySelectorAll('img')).toHaveLength(images)
  })
})
