import { describe, expect, it } from 'vitest'
import { MAX_TURN_DIFF_PREVIEW_CHARS, parseTurnDiff } from '@/features/agent/lib/turn/turn-diff'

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

  it('reads a tool edit’s bare unified diff as a change to its file, not a rename', () => {
    const edit =
      '--- a/app.py\n+++ b/app.py\n@@ -1 +1 @@\n-old\n+new\n--- /dev/null\n+++ b/n.md\n@@ -0,0 +1 @@\n+one\n'
    const files = parseTurnDiff(edit, 't').map((i) => i.type === 'diff' && i.fileDiff)
    expect(files).toMatchObject([{ name: 'app.py', type: 'change' }, { name: 'n.md' }])
    expect(files.map((f) => f && f.prevName)).toEqual([undefined, undefined])
  })

  it('names a file outside the workspace by the absolute path its call names', () => {
    const edit = '--- /dev/null\n+++ b/home/me/.claude/plans/p.md\n@@ -0,0 +1 @@\n+one\n'
    const named = (target?: string) =>
      parseTurnDiff(edit, 't', target).map((i) => i.type === 'diff' && i.fileDiff.name)
    expect(named('/home/me/.claude/plans/p.md')).toEqual(['/home/me/.claude/plans/p.md'])
    expect(named('home/me/.claude/plans/p.md')).toEqual(['home/me/.claude/plans/p.md'])
    expect(named()).toEqual(['home/me/.claude/plans/p.md'])
    const change = '--- a/r/a.ts\n+++ b/r/a.ts\n@@ -1 +1 @@\n-a\n+b\n'
    const [file] = parseTurnDiff(change, 't', '/r/a.ts')
    expect(file?.type === 'diff' && file.fileDiff).toMatchObject({
      name: '/r/a.ts',
      type: 'change',
    })
  })
})
