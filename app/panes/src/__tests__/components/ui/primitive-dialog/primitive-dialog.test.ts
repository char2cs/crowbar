import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { dialogQueue } from '@/components/ui/primitive-dialog/dialog-queue'
import type { DialogRequest } from '@/components/ui/primitive-dialog/dialog-request'
import {
  primitiveConfirm,
  primitivePrompt,
} from '@/components/ui/primitive-dialog/primitive-dialog'
import {
  hasNativeChrome,
  nativeConfirm,
} from '@/features/window/native-chrome/native-chrome-bridge'

vi.mock('@/features/window/native-chrome/native-chrome-bridge', () => ({
  hasNativeChrome: vi.fn(() => false),
  nativeConfirm: vi.fn(async () => true),
}))

let delivered: DialogRequest[] = []
let detach = () => {}

beforeEach(() => {
  delivered = []
  detach = dialogQueue.attach((request) => delivered.push(request))
})

afterEach(() => {
  detach()
  vi.mocked(hasNativeChrome).mockReturnValue(false)
  vi.clearAllMocks()
})

it.each([
  ['confirms', 'onConfirm', true],
  ['dismisses', 'onDismiss', false],
] as const)('resolves a confirm request that %s', async (_name, action, expected) => {
  const answer = primitiveConfirm('Sure?')
  const request = delivered[0] as Extract<DialogRequest, { kind: 'confirm' }>
  request[action]()
  await expect(answer).resolves.toBe(expected)
})

it('queues a confirm with default labels', () => {
  void primitiveConfirm('Sure?')
  expect(delivered[0]).toMatchObject({
    kind: 'confirm',
    message: 'Sure?',
    title: 'Confirm',
    confirmLabel: 'Confirm',
    cancelLabel: 'Cancel',
    destructive: false,
  })
})

it('queues a confirm with the options it is given', () => {
  void primitiveConfirm('Delete?', {
    title: 'Delete',
    confirmLabel: 'Remove',
    cancelLabel: 'Keep',
    destructive: true,
  })
  expect(delivered[0]).toMatchObject({
    title: 'Delete',
    confirmLabel: 'Remove',
    cancelLabel: 'Keep',
    destructive: true,
  })
})

it('hands a text confirm to the native chrome when there is one', async () => {
  vi.mocked(hasNativeChrome).mockReturnValue(true)
  await expect(primitiveConfirm('Sure?')).resolves.toBe(true)
  expect(nativeConfirm).toHaveBeenCalledWith({
    message: 'Sure?',
    title: 'Confirm',
    confirmLabel: 'Confirm',
    cancelLabel: 'Cancel',
    destructive: false,
  })
  expect(delivered).toEqual([])
})

it('keeps a non-text confirm in the web dialog even with native chrome', () => {
  vi.mocked(hasNativeChrome).mockReturnValue(true)
  void primitiveConfirm(42)
  expect(nativeConfirm).not.toHaveBeenCalled()
  expect(delivered).toHaveLength(1)
})

it('resolves a prompt with the entered text', async () => {
  const answer = primitivePrompt('Name?')
  const request = delivered[0] as Extract<DialogRequest, { kind: 'prompt' }>
  request.onConfirm('crowbar')
  await expect(answer).resolves.toBe('crowbar')
})

it('resolves a dismissed prompt with null', async () => {
  const answer = primitivePrompt('Name?')
  delivered[0]?.onDismiss()
  await expect(answer).resolves.toBeNull()
})

it('queues a prompt with default labels and an empty value', () => {
  void primitivePrompt('Name?')
  expect(delivered[0]).toMatchObject({
    kind: 'prompt',
    title: 'Input',
    defaultValue: '',
    confirmLabel: 'OK',
    cancelLabel: 'Cancel',
  })
})

it('queues a prompt with the options it is given', () => {
  void primitivePrompt('Name?', { title: 'Rename', defaultValue: 'old', placeholder: 'name' })
  expect(delivered[0]).toMatchObject({ title: 'Rename', defaultValue: 'old', placeholder: 'name' })
})
