import { describe, expect, it } from 'vitest'
import { loadPhosphorIcon } from '@/entries/chat-pane/phosphor-set'

describe('loadPhosphorIcon', () => {
  it.each([
    ['tree-structure', 'TreeStructureIcon', 'regular'],
    ['lock-fill', 'LockIcon', 'fill'],
    ['star-duotone', 'StarIcon', 'duotone'],
    ['number-circle-one', 'NumberCircleOneIcon', 'regular'],
  ])('finds %s', async (name, component, weight) => {
    const found = await loadPhosphorIcon(name)
    expect((found?.Glyph as { displayName?: string }).displayName).toBe(component)
    expect(found?.weight).toBe(weight)
  })

  it.each(['', 'no-such-icon', 'Tree-Structure', '../index', '-fill'])(
    'finds nothing named %j',
    async (name) => {
      await expect(loadPhosphorIcon(name)).resolves.toBeNull()
    },
  )
})
