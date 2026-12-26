import { describe, expect, it, vi } from 'vitest'

type Emitted = {
  action: string
  options: { id?: string; title?: string; updates?: { title?: string } }
}

async function freshManager() {
  vi.resetModules()
  const { toastManager } = await import('@/lib/interaction/toast-manager')
  const emitted: Emitted[] = []
  return { toastManager, emitted, listener: (data: unknown) => emitted.push(data as Emitted) }
}

describe('toastManager', () => {
  it.each([
    {
      name: 'replays toasts added before a listener subscribed',
      run: async () => {
        const { toastManager, emitted, listener } = await freshManager()
        toastManager.add({ id: 'a', title: 'first' })
        toastManager[' subscribe'](listener)
        return emitted.map((e) => e.options.id)
      },
      expected: ['a'],
    },
    {
      name: 'drops a held toast that was closed before subscription',
      run: async () => {
        const { toastManager, emitted, listener } = await freshManager()
        toastManager.add({ id: 'a' })
        toastManager.close('a')
        toastManager[' subscribe'](listener)
        return emitted.filter((e) => e.action === 'add').map((e) => e.options.id)
      },
      expected: [],
    },
    {
      name: 'drops every held toast on a close without id',
      run: async () => {
        const { toastManager, emitted, listener } = await freshManager()
        toastManager.add({ id: 'a' })
        toastManager.add({ id: 'b' })
        toastManager.close()
        toastManager[' subscribe'](listener)
        return emitted.filter((e) => e.action === 'add').map((e) => e.options.id)
      },
      expected: [],
    },
    {
      name: 'applies updates to a held toast before replay',
      run: async () => {
        const { toastManager, emitted, listener } = await freshManager()
        toastManager.add({ id: 'a', title: 'old' })
        toastManager.update('a', { title: 'new' })
        toastManager[' subscribe'](listener)
        return emitted.filter((e) => e.action === 'add').map((e) => e.options.title)
      },
      expected: ['new'],
    },
    {
      name: 'passes toasts straight through once listening',
      run: async () => {
        const { toastManager, emitted, listener } = await freshManager()
        toastManager[' subscribe'](listener)
        toastManager.add({ id: 'live' })
        return emitted.map((e) => e.options.id)
      },
      expected: ['live'],
    },
    {
      name: 'holds again after the last listener leaves',
      run: async () => {
        const { toastManager, emitted, listener } = await freshManager()
        toastManager[' subscribe'](listener)()
        toastManager.add({ id: 'late' })
        return emitted.length
      },
      expected: 0,
    },
    {
      name: 'replays a promise toast started before subscription',
      run: async () => {
        const { toastManager, emitted, listener } = await freshManager()
        const value = Promise.resolve(1)
        const returned = toastManager.promise(value, { loading: 'x', success: 'y', error: 'z' })
        toastManager[' subscribe'](listener)
        return [returned === value, emitted.map((e) => e.action)]
      },
      expected: [true, ['promise']],
    },
  ])('$name', async ({ run, expected }) => {
    expect(await run()).toEqual(expected)
  })
})
