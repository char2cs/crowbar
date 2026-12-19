import { renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/features/agent/components/use-window-chord.test.ts
import { useWindowChord } from '@/features/agent/components/frame/use-window-chord'
import * as registry from '@/features/workspace/stores/registry/workspace-store-registry'
=======
import { useWindowChord } from '@/features/agent/components/frame/use-window-chord'
import * as registry from '@/features/workspace/stores/registry/workspace-store-registry'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/components/frame/use-window-chord.test.ts

function setup(over: { chord?: string; enabled?: boolean; active?: string | null } = {}) {
  vi.spyOn(registry, 'getActiveWorkspaceId').mockReturnValue(
    over.active === undefined ? 'w1' : over.active,
  )
  const onChord = vi.fn()
  const hook = renderHook(
    (enabled: boolean) =>
      useWindowChord({ chord: over.chord ?? 'shift+k', enabled, wsId: 'w1', onChord }),
    { initialProps: over.enabled ?? true },
  )
  return { onChord, ...hook }
}

function press(init: KeyboardEventInit) {
  const event = new KeyboardEvent('keydown', { cancelable: true, ...init })
  window.dispatchEvent(event)
  return event
}

beforeEach(() => vi.restoreAllMocks())
afterEach(() => vi.restoreAllMocks())

describe('useWindowChord', () => {
  it('fires once and takes the key when its workspace is the active one', () => {
    const { onChord } = setup()
    const event = press({ key: 'K', shiftKey: true })
    expect(onChord).toHaveBeenCalledTimes(1)
    expect(event.defaultPrevented).toBe(true)
  })

  it.each([
    { name: 'another chord', over: {}, init: { key: 'j', shiftKey: true } },
    {
      name: 'another workspace being active',
      over: { active: 'w2' },
      init: { key: 'k', shiftKey: true },
    },
    { name: 'no chord being set', over: { chord: '' }, init: { key: 'k', shiftKey: true } },
    { name: 'it being switched off', over: { enabled: false }, init: { key: 'k', shiftKey: true } },
  ])('stays quiet for $name', ({ over, init }) => {
    const { onChord } = setup(over)
    const event = press(init)
    expect(onChord).not.toHaveBeenCalled()
    expect(event.defaultPrevented).toBe(false)
  })

  it('leaves a key something else already took', () => {
    const { onChord } = setup()
    window.addEventListener('keydown', (event) => event.preventDefault(), {
      once: true,
      capture: true,
    })
    press({ key: 'k', shiftKey: true })
    expect(onChord).not.toHaveBeenCalled()
  })

  it('stops listening once switched off or unmounted', () => {
    const { onChord, rerender, unmount } = setup()
    rerender(false)
    press({ key: 'k', shiftKey: true })
    unmount()
    press({ key: 'k', shiftKey: true })
    expect(onChord).not.toHaveBeenCalled()
  })
})
