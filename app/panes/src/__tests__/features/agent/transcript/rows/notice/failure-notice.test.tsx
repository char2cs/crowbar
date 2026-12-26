import '@/styles/text/selection.css'
import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { FailureNotice } from '@/features/agent/transcript/rows/notice/failure-notice'

const selectable = (el: Element) => getComputedStyle(el).getPropertyValue('user-select')

describe('FailureNotice', () => {
  it('lets its text be selected but not its actions', () => {
    render(
      <FailureNotice
        tone="danger"
        headline="Agent failed"
        hint="Check the logs"
        actions={<button type="button">Retry</button>}
      />,
    )

    expect(selectable(screen.getByText('Agent failed'))).toBe('text')
    expect(selectable(screen.getByText('Check the logs'))).toBe('text')
    expect(selectable(screen.getByRole('button', { name: 'Retry' }))).toBe('none')
  })
})
