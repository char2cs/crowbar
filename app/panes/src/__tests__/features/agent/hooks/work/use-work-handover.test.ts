import { act, renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useWorkHandover } from '@/features/agent/hooks/work/use-work-handover'
import type { DisplayRow } from '@/features/agent/transcript/lib/row/display-row'

const live = (id: string): DisplayRow => ({ id, members: [id], open: true })
const done = (id: string): DisplayRow => ({ id, members: [id] })

const watch = (rows: DisplayRow[]) =>
  renderHook((next: DisplayRow[]) => useWorkHandover(next), { initialProps: rows })

describe('useWorkHandover', () => {
  it('names the block that left the live line until it is settled', () => {
    const view = watch([live('g:a')])
    expect(view.result.current.id).toBeUndefined()

    view.rerender([done('g:a')])
    expect(view.result.current.id).toBe('g:a')
    view.rerender([done('g:a'), live('g:b')])
    expect(view.result.current.id).toBe('g:a')

    act(() => view.result.current.settle())
    expect(view.result.current.id).toBeUndefined()
    view.rerender([done('g:a'), done('g:b')])
    expect(view.result.current.id).toBe('g:b')
  })

  it('names nothing for a transcript that was already finished', () => {
    expect(watch([done('g:a')]).result.current.id).toBeUndefined()
  })
})
