import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ErrorBoundary } from '@/components/error-boundary'

const failure = { shouldThrow: true }

function Fragile() {
  if (failure.shouldThrow) throw new Error('boom')
  return <p>recovered</p>
}

beforeEach(() => {
  failure.shouldThrow = true
  vi.spyOn(console, 'error').mockImplementation(() => undefined)
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

describe('ErrorBoundary', () => {
  it('renders its children when nothing throws', () => {
    failure.shouldThrow = false
    render(
      <ErrorBoundary>
        <Fragile />
      </ErrorBoundary>,
    )

    expect(screen.getByText('recovered')).toBeInTheDocument()
  })

  it('shows the error message and recovers on Try again', () => {
    render(
      <ErrorBoundary>
        <Fragile />
      </ErrorBoundary>,
    )
    expect(screen.getByText('Something went wrong')).toBeInTheDocument()
    expect(screen.getByText('boom')).toBeInTheDocument()

    failure.shouldThrow = false
    fireEvent.click(screen.getByRole('button', { name: 'Try again' }))

    expect(screen.getByText('recovered')).toBeInTheDocument()
  })

  it.each([
    ['a node', <p key="n">custom fallback</p>],
    ['a function of retry', () => <p>custom fallback</p>],
  ])('renders %s fallback instead of the default card', (_name, fallback) => {
    render(
      <ErrorBoundary fallback={fallback}>
        <Fragile />
      </ErrorBoundary>,
    )

    expect(screen.getByText('custom fallback')).toBeInTheDocument()
    expect(screen.queryByText('Something went wrong')).toBeNull()
  })

  it('clears the error when the reset key changes', () => {
    const { rerender } = render(
      <ErrorBoundary resetKey="a">
        <Fragile />
      </ErrorBoundary>,
    )
    failure.shouldThrow = false
    rerender(
      <ErrorBoundary resetKey="b">
        <Fragile />
      </ErrorBoundary>,
    )

    expect(screen.getByText('recovered')).toBeInTheDocument()
  })
})
