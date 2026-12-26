import { describe, expect, it, vi } from 'vitest'
import { modalServes } from '@/features/extension-page/frame/session/modal-handlers'

function serve() {
  const modal = {
    close: vi.fn(),
    workStarted: vi.fn(),
    workFinished: vi.fn(),
    title: vi.fn(),
    fit: vi.fn(),
    handlesDismiss: vi.fn(),
  }
  const ask = vi.fn()
  const serves = modalServes({ modal, ask, unreadable: 'unreadable' })
  return { modal, ask, say: (kind: string, frame: object = {}) => serves[kind]!({ ...frame }) }
}

describe('modalServes', () => {
  it('hands each dialog frame to its handler', () => {
    const { modal, ask, say } = serve()

    say('modal.setBusy', { busy: true })
    say('modal.setBusy', { busy: false })
    say('modal.setTitle', { title: 'Discard?' })
    say('pane.setHeight', { height: 90 })
    say('modal.onDismissRequest')

    expect(modal.workStarted).toHaveBeenCalledOnce()
    expect(modal.workFinished).toHaveBeenCalledOnce()
    expect(modal.title).toHaveBeenCalledWith('Discard?')
    expect(modal.fit).toHaveBeenCalledWith(90)
    expect(modal.handlesDismiss).toHaveBeenCalledWith(ask)
  })

  it.each([
    ['modal.close', { result: { consent: 'destroy' } }],
    ['modal.close', { result: [] }],
    ['modal.setBusy', { busy: 'yes' }],
    ['modal.setTitle', {}],
    ['pane.setHeight', { height: '9' }],
    ['modal.dismissAnswer', {}],
  ])('refuses an unreadable %s', (kind, frame) => {
    const { modal, say } = serve()

    expect(say(kind, frame)).toBe('unreadable')
    for (const handler of Object.values(modal)) expect(handler).not.toHaveBeenCalled()
  })

  it.each([
    ['modal.close', {}, [[undefined]]],
    ['modal.close', { result: { value: 1 } }, [[{ value: 1 }]]],
    ['modal.dismissAnswer', { close: true }, [[]]],
    ['modal.dismissAnswer', { close: false }, []],
  ])('closes for %s %j as asked', (kind, frame, calls) => {
    const { modal, say } = serve()

    say(kind, frame)

    expect(modal.close.mock.calls).toEqual(calls)
  })
})
