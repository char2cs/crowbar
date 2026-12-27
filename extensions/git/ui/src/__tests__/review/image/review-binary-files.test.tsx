import { fireEvent, render, screen } from '@testing-library/react'
import { request } from '@crowbar/pane-sdk'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { ReviewBinaryFiles } from '@/review/image/review-binary-files'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn(() => () => {}) } }))

const requestMock = vi.mocked(request)

const OLD = 'T0xE'

const NEW = 'TkVX'

const SCOPE = { wsId: 'ws-1' }

interface Reply {
  old: string | null
  next: string | null
  tooLarge?: boolean
}

function answer(old: string | null, next: string | null, tooLarge = false): Reply {
  return { old, next, tooLarge }
}

function serve(reply: Reply) {
  requestMock.mockImplementation(async (_action, args) => {
    const { side } = args as { side: 'old' | 'new' }
    const data = side === 'old' ? reply.old : reply.next
    return { data, next: 0, too_large: reply.tooLarge ?? false }
  })
}

function open(path: string) {
  fireEvent.click(screen.getByRole('button', { name: new RegExp(path.replace('.', '\\.')) }))
}

function sources(): string[] {
  return screen.getAllByRole('img').map((img) => img.getAttribute('src') ?? '')
}

beforeEach(() => {
  requestMock.mockReset()
})

describe('ReviewBinaryFiles', () => {
  it('lists every binary file by kind without reading any of them', () => {
    render(<ReviewBinaryFiles scope={SCOPE} files={[listed('logo.png'), listed('data.bin')]} />)

    expect(screen.getByText('logo.png')).toBeTruthy()
    expect(screen.getByText('Image')).toBeTruthy()
    expect(screen.getByText('data.bin')).toBeTruthy()
    expect(screen.getByText('Binary file')).toBeTruthy()
    expect(screen.queryByRole('button', { name: /data\.bin/ })).toBeNull()
    expect(requestMock).not.toHaveBeenCalled()
  })

  it('shows a long list a hundred at a time', () => {
    const files = Array.from({ length: 250 }, (_, at) => listed(`f${at}.bin`))
    render(<ReviewBinaryFiles scope={SCOPE} files={files} />)
    expect(screen.getAllByText('Binary file')).toHaveLength(100)

    fireEvent.click(screen.getByRole('button', { name: 'Show more (150)' }))
    fireEvent.click(screen.getByRole('button', { name: 'Show more (50)' }))

    expect(screen.getAllByText('Binary file')).toHaveLength(250)
    expect(screen.queryByRole('button', { name: /Show more/ })).toBeNull()
  })

  it.each([
    {
      name: 'both sides of a changed image',
      overrides: {},
      reply: answer(OLD, NEW),
      shown: [OLD, NEW],
    },
    {
      name: 'only the new side of an added image',
      overrides: { status: 'added' },
      reply: answer(null, NEW),
      shown: [NEW],
    },
    {
      name: 'only the old side of a deleted image',
      overrides: { status: 'deleted' },
      reply: answer(OLD, null),
      shown: [OLD],
    },
  ] as const)('reads and shows $name once opened', async ({ overrides, reply, shown }) => {
    serve(reply)
    render(<ReviewBinaryFiles scope={SCOPE} files={[listed('logo.png', overrides)]} />)

    open('logo.png')

    await screen.findAllByRole('img')
    expect(sources()).toEqual(shown.map((blob) => `data:image/*;base64,${blob}`))
    expect(requestMock).toHaveBeenCalledWith('git.diff', {
      workspace: 'ws-1',
      view: 'images',
      path: 'logo.png',
      side: 'new',
      offset: 0,
    })
  })

  it('reads the old side of a renamed image from its old path, within the commit', async () => {
    serve(answer(OLD, NEW))
    const renamed = listed('mark.svg', { status: 'renamed', oldPath: 'logo.png' })
    render(<ReviewBinaryFiles scope={{ wsId: 'ws-1', commit: 'abc' }} files={[renamed]} />)

    open('mark.svg')

    await screen.findAllByRole('img')
    expect(sources()).toEqual([`data:image/*;base64,${OLD}`, `data:image/svg+xml;base64,${NEW}`])
    expect(requestMock).toHaveBeenCalledWith('git.diff', {
      workspace: 'ws-1',
      commit: 'abc',
      view: 'images',
      path: 'mark.svg',
      oldPath: 'logo.png',
      side: 'old',
      offset: 0,
    })
  })

  it('puts together an image that arrives in pieces', async () => {
    requestMock.mockImplementation(async (_action, args) => {
      const { side, offset } = args as { side: string; offset: number }
      if (side === 'old') return { data: null, next: 0, too_large: false }
      return offset === 0
        ? { data: 'TkVX', next: 3, too_large: false }
        : { data: 'TkVY', next: 0, too_large: false }
    })
    render(<ReviewBinaryFiles scope={SCOPE} files={[listed('logo.png')]} />)

    open('logo.png')

    await screen.findAllByRole('img')
    expect(sources()).toEqual(['data:image/*;base64,TkVXTkVY'])
    expect(requestMock).toHaveBeenCalledTimes(3)
  })

  it('says so for an image over the limit', async () => {
    serve(answer(null, null, true))
    render(<ReviewBinaryFiles scope={SCOPE} files={[listed('logo.png')]} />)

    open('logo.png')

    expect(await screen.findByText('File side too large')).toBeTruthy()
    expect(screen.queryByRole('img')).toBeNull()
  })

  it('says so for a failed read', async () => {
    requestMock.mockRejectedValue(new Error('no'))
    render(<ReviewBinaryFiles scope={SCOPE} files={[listed('logo.png')]} />)

    open('logo.png')

    expect(await screen.findByText('Image unavailable')).toBeTruthy()
    expect(screen.queryByRole('img')).toBeNull()
  })
})
