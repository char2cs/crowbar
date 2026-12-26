import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { emojiCategoryIcons, emojiSearchIcons } from '@/components/ui/emoji/emoji-picker-icons'

describe('emojiCategoryIcons', () => {
  it.each([
    'activity',
    'custom',
    'flags',
    'foods',
    'frequent',
    'nature',
    'objects',
    'people',
    'places',
    'symbols',
  ] as const)('draws an svg for the %s category in both states', (category) => {
    const { outline, solid } = emojiCategoryIcons[category]

    expect(render(outline).container.querySelector('svg')).not.toBeNull()
    expect(render(solid).container.querySelector('svg')).not.toBeNull()
  })
})

describe('emojiSearchIcons', () => {
  it.each(['delete', 'loupe'] as const)('draws an svg for %s', (name) => {
    expect(render(emojiSearchIcons[name]).container.querySelector('svg')).not.toBeNull()
  })
})
