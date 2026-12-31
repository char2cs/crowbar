import { afterEach, beforeEach, expect, it } from 'vitest'
import { dialogQueue } from '@/components/ui/primitive-dialog/dialog-queue'
import type { DialogRequest } from '@/components/ui/primitive-dialog/dialog-request'
import {
  primitiveConfirm,
  primitivePrompt,
} from '@/components/ui/primitive-dialog/primitive-dialog'
import { enterSheetShell, leaveSheetShell } from '@/__tests__/__fixtures__/shell/sheet-shell'
import type { WishAnswer } from '@/sdk/wish/answer/wish-answer'

let delivered: DialogRequest[] = []
let detach = () => {}

beforeEach(() => {
  delivered = []
  detach = dialogQueue.attach((request) => delivered.push(request))
})

afterEach(() => {
  detach()
  leaveSheetShell()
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

it.each<{ answer: WishAnswer; destructive: boolean; role: string; expected: boolean }>([
  { answer: { kind: 'confirmed' }, destructive: true, role: 'dangerous', expected: true },
  { answer: { kind: 'closed' }, destructive: false, role: 'main', expected: false },
])('asks a shell that confirms itself: $answer.kind', async (asked) => {
  const shell = enterSheetShell('confirm')
  const { destructive } = asked
  const answer = primitiveConfirm('It is gone.', {
    title: 'Delete?',
    confirmLabel: 'Delete',
    destructive,
  })

  await shell.answer(asked.answer)

  await expect(answer).resolves.toBe(asked.expected)
  expect(delivered).toEqual([])
  expect(shell.wishOf('confirm')).toMatchObject({
    title: 'Delete?',
    message: 'It is gone.',
    accept: { title: 'Delete', role: asked.role },
    cancel: { title: 'Cancel', role: 'cancel' },
  })
})

it.each<{ answer: WishAnswer; expected: string | null }>([
  { answer: { kind: 'name', text: 'new' }, expected: 'new' },
  { answer: { kind: 'closed' }, expected: null },
])('asks a shell for a name: $answer.kind', async ({ answer, expected }) => {
  const shell = enterSheetShell('name')
  const name = primitivePrompt('Name?', { title: 'Rename', defaultValue: 'old' })

  await shell.answer(answer)

  await expect(name).resolves.toBe(expected)
  expect(delivered).toEqual([])
  expect(shell.wishOf('name')).toMatchObject({ title: 'Rename', text: 'old' })
})
