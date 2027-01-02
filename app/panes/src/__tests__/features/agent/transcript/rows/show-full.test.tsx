import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '@/lib/errors/problem/api-error'
import { showFull } from '@/features/agent/stores/feed/chat-feed'
import { expectReported, watchToasts } from '@/__tests__/__fixtures__/daemon/reports'
import { ReadOnContext } from '@/features/agent/transcript/hooks/pin/read-on-context'
import { ShowFull } from '@/features/agent/transcript/rows/show-full'

vi.mock('@/features/agent/stores/feed/chat-feed', () => ({ showFull: vi.fn() }))

beforeEach(() => {
  vi.mocked(showFull).mockReset()
})

describe('ShowFull', () => {
  it.each([
    { state: 'whole', fullSeq: undefined, buttons: 0 },
    { state: 'preview', fullSeq: 9, buttons: 1 },
  ])('draws $buttons buttons for a $state item', ({ fullSeq, buttons }) => {
    render(<ShowFull chatId="c1" id="t:x" fullSeq={fullSeq} what="diff" />)
    expect(screen.queryAllByRole('button', { name: 'Show full diff' })).toHaveLength(buttons)
  })

  it('says the text is a preview and fetches the whole of it on request, once at a time', async () => {
    let done!: () => void
    vi.mocked(showFull).mockReturnValue(new Promise<void>((resolve) => (done = resolve)))
    const readOn = vi.fn()
    render(
      <ReadOnContext.Provider value={readOn}>
        <ShowFull chatId="c1" id="t:x" fullSeq={9} what="diff" />
      </ReadOnContext.Provider>,
    )
    expect(screen.getByText(/preview/i)).toBeInTheDocument()
    const button = screen.getByRole('button', { name: 'Show full diff' })
    fireEvent.click(button)
    fireEvent.click(button)
    expect(showFull).toHaveBeenCalledTimes(1)
    expect(showFull).toHaveBeenCalledWith('c1', 't:x', readOn)
    expect(readOn).toHaveBeenCalledOnce()
    expect(button).toBeDisabled()
    done()
    await waitFor(() => expect(button).toBeEnabled())
  })

  it('stays ready to try again when the fetch fails', async () => {
    const toasts = watchToasts()
    vi.mocked(showFull).mockImplementation(() => Promise.reject(new ApiError('offline', 503)))
    render(<ShowFull chatId="c1" id="t:x" fullSeq={9} what="diff" />)
    fireEvent.click(screen.getByRole('button', { name: 'Show full diff' }))
    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Show full diff' })).toBeEnabled(),
    )
    expectReported(toasts, 'Load the full diff', 'offline')
  })
})
