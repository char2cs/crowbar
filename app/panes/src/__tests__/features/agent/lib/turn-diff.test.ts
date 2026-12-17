import { describe, expect, it } from 'vitest'
import { MAX_TURN_DIFF_PREVIEW_CHARS, parseTurnDiff } from '@/features/agent/lib/turn-diff'

const GIT_DIFF = [
  'diff --git a/src/a.ts b/src/a.ts',
  'index 111..222 100644',
  '--- a/src/a.ts',
  '+++ b/src/a.ts',
  '@@ -1 +1 @@',
  '-old',
  '+new',
  '',
].join('\n')

const BARE_DIFF = ['--- a/src/a.ts', '+++ b/src/a.ts', '@@ -1 +1 @@', '-old', '+new', ''].join('\n')

describe('parseTurnDiff', () => {
  it.each([
    ['an empty diff', ''],
    ['a diff past the preview limit', 'x'.repeat(MAX_TURN_DIFF_PREVIEW_CHARS + 1)],
  ])('previews nothing for %s', (_name, diff) => {
    expect(parseTurnDiff(diff, 't1')).toEqual([])
  })

  it('gives each changed file an id under its turn and one version for the whole diff', () => {
    const items = parseTurnDiff(GIT_DIFF, 't1')
    expect(items).toHaveLength(1)
    expect(items[0]).toMatchObject({ id: 't1:0:0', type: 'diff' })
    expect(items[0]?.version).toBe(parseTurnDiff(GIT_DIFF, 't1')[0]?.version)
  })

  it('versions a changed diff differently', () => {
    const changed = GIT_DIFF.replace('+new', '+newer')
    expect(parseTurnDiff(changed, 't1')[0]?.version).not.toBe(
      parseTurnDiff(GIT_DIFF, 't1')[0]?.version,
    )
  })

  it('strips the a/ b/ prefixes from a bare patch', () => {
    const [item] = parseTurnDiff(BARE_DIFF, 't1')
    expect(item?.type === 'diff' && item.fileDiff.name).toBe('src/a.ts')
  })
})
