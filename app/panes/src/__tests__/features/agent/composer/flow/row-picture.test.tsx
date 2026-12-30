import { render, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { RowPicture } from '@/features/agent/composer/flow/row-picture'

const fetched = vi.fn<typeof fetch>()
const PATH = '/v1/spaces/s1/folders/f1/icon?v=a1'

beforeEach(() => vi.stubGlobal('fetch', fetched))
afterEach(() => {
  vi.unstubAllGlobals()
  fetched.mockReset()
})

const drawn = (path: string) => <RowPicture path={path} fallback={<span>folder</span>} />
const source = (container: HTMLElement) => container.querySelector('img')?.getAttribute('src')

describe('RowPicture', () => {
  it('shows the picture it read, and reads another for another row', async () => {
    fetched.mockImplementation(async (url) => new Response(String(url)))
    const { container, rerender } = render(drawn(PATH))
    await waitFor(() => expect(source(container)).toMatch(/^data:/))
    expect(String(fetched.mock.calls[0]![0])).toContain(PATH)
    const first = source(container)
    rerender(drawn(`${PATH}2`))
    await waitFor(() => expect(source(container)).toMatch(/^data:/))
    expect(source(container)).not.toBe(first)
  })

  it.each([
    ['the Engine refuses it', () => Promise.resolve(new Response('', { status: 404 }))],
    ['the Engine can’t be reached', () => Promise.reject(new Error('down'))],
  ])('shows the fallback when %s', async (_, answer) => {
    fetched.mockImplementation(answer)
    const { container } = render(drawn(PATH))
    await waitFor(() => expect(fetched).toHaveBeenCalled())
    expect(container.textContent).toBe('folder')
    expect(container.querySelector('img')).toBeNull()
  })
})
