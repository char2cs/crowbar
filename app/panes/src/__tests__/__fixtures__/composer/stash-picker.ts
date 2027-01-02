import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { drawChatView, focusBox } from '@/__tests__/__fixtures__/chat/agent-chat-view'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { savePromptStashes } from '@/features/agent/composer/draft/stash/prompt-stash-persistence'
import { promptStashRegistry } from '@/features/agent/stores/prompt/prompt-stash-registry'

export const holdStashes = (...words: string[]) =>
  savePromptStashes(
    promptStashRegistry,
    'w1',
    'c1',
    words.map((word) => ({ id: word, markdown: word, createdAt: '2026-01-02T03:04:05.000Z' })),
  )

export async function drawRunningWithStashes(...words: string[]) {
  const l = ledger('c1')
  seedFeed('c1', [l.prompt('r0', 'earlier'), l.start('turn-0', 'r0')])
  holdStashes(...words)
  drawChatView('c1')
  await focusBox()
}

export async function pickFromAddMenu(name: RegExp) {
  const user = userEvent.setup()
  await user.click(screen.getByRole('button', { name: /add to this message/i }))
  await user.click(await screen.findByRole('menuitem', { name }))
}

export const openStashes = () => pickFromAddMenu(/restore stash/i)

export const stashPicker = () => screen.queryByRole('menu', { name: 'Stashed prompts' })
export const stashEntry = (name: RegExp) => screen.getByRole('menuitem', { name })
