import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { reviewTabItems } from '@/review/components/review-tab-items'

function badgeText(item: ReturnType<typeof reviewTabItems>[number]): string | null {
  if (!item.badge) return null
  return render(<>{item.badge}</>).container.textContent
}

describe('reviewTabItems', () => {
  it.each([
    { threads: 2, files: 5, conversation: '2', changed: '5' },
    { threads: 0, files: undefined, conversation: '0', changed: null },
  ])('badges the tabs with $threads threads and $files files', (scenario) => {
    const [conversation, changed] = reviewTabItems(scenario.threads, scenario.files)

    expect([conversation.value, conversation.label]).toEqual(['conversation', 'Conversation'])
    expect([changed.value, changed.label]).toEqual(['files', 'Files changed'])
    expect(badgeText(conversation)).toBe(scenario.conversation)
    expect(badgeText(changed)).toBe(scenario.changed)
  })
})
