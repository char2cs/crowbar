import { render, screen } from '@testing-library/react'
import { act } from 'react'
import { beforeEach, describe, expect, it } from 'vitest'
import { DaemonHaltGate } from '@/features/window/components/dialog/daemon-halt-gate'
import { useDaemonHaltStore } from '@/features/window/stores/notice/daemon-halt-store'

beforeEach(() => {
  useDaemonHaltStore.getState().clear()
})

describe('DaemonHaltGate', () => {
  it('renders its children while the daemon has not halted', () => {
    render(
      <DaemonHaltGate>
        <p>workbench</p>
      </DaemonHaltGate>,
    )

    expect(screen.getByText('workbench')).toBeTruthy()
    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('replaces its children with the halt reason', () => {
    render(
      <DaemonHaltGate>
        <p>workbench</p>
      </DaemonHaltGate>,
    )

    act(() => useDaemonHaltStore.getState().halt('layout 9 is newer'))

    expect(screen.getByRole('alert').textContent).toContain('layout 9 is newer')
    expect(screen.queryByText('workbench')).toBeNull()
  })
})
