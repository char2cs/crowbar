import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { ErrorBoundary } from '@/components/error-boundary'

let broken = true

function Flaky() {
  if (broken) throw new Error('boom')
  return <p>recovered</p>
}

function Keyed({ fallback }: { fallback?: ReactNode }) {
  const [key, setKey] = useState(0)
  return (
    <>
      <button onClick={() => setKey(key + 1)}>advance</button>
      <ErrorBoundary resetKey={key} fallback={fallback}>
        <Flaky />
      </ErrorBoundary>
    </>
  )
}

describe('ErrorBoundary', () => {
  beforeEach(() => {
    broken = true
    vi.spyOn(console, 'error').mockImplementation(() => undefined)
  })

  afterEach(() => vi.restoreAllMocks())

  it('renders children when nothing throws', () => {
    broken = false
    render(
      <ErrorBoundary>
        <Flaky />
      </ErrorBoundary>,
    )
    expect(screen.getByText('recovered')).toBeTruthy()
  })

  it('shows the error message and retries from the default fallback', async () => {
    render(
      <ErrorBoundary>
        <Flaky />
      </ErrorBoundary>,
    )
    expect(screen.getByText('Something went wrong')).toBeTruthy()
    expect(screen.getByText('boom')).toBeTruthy()
    broken = false
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(screen.getByText('recovered')).toBeTruthy()
  })

  it.each([['a node fallback', <p key="n">static fallback</p>, 'static fallback']])(
    'renders %s',
    (_name, fallback, text) => {
      render(
        <ErrorBoundary fallback={fallback}>
          <Flaky />
        </ErrorBoundary>,
      )
      expect(screen.getByText(text)).toBeTruthy()
    },
  )

  it('hands retry to a function fallback', async () => {
    render(
      <ErrorBoundary fallback={(retry) => <button onClick={retry}>again</button>}>
        <Flaky />
      </ErrorBoundary>,
    )
    broken = false
    await userEvent.click(screen.getByRole('button', { name: 'again' }))
    expect(screen.getByText('recovered')).toBeTruthy()
  })

  it('resets when the reset key changes', async () => {
    render(<Keyed />)
    expect(screen.getByText('boom')).toBeTruthy()
    broken = false
    await userEvent.click(screen.getByRole('button', { name: 'advance' }))
    expect(screen.getByText('recovered')).toBeTruthy()
  })
})
