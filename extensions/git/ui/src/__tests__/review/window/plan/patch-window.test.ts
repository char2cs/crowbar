import { describe, expect, it } from 'vitest'
import { planWindow as planFor } from '@/review/window/plan/patch-window'
import type { WindowInput } from '@/review/window/plan/window-input'

const MAX_MATERIALIZED_FILES = 40

interface TestInput extends Omit<WindowInput, 'linesOf' | 'isViewed'> {
  lineCounts: Readonly<Record<string, number>>
  viewed?: ReadonlySet<string>
}

function planWindow({ lineCounts, viewed, ...rest }: TestInput) {
  return planFor({
    ...rest,
    linesOf: (path) => lineCounts[path] ?? 0,
    isViewed: (path) => viewed?.has(path) === true,
  })
}

function makePaths(n: number, prefix = 'f'): string[] {
  return Array.from({ length: n }, (_, i) => `${prefix}${i}`)
}

function uniformCounts(paths: readonly string[], lines: number): Record<string, number> {
  return Object.fromEntries(paths.map((p) => [p, lines]))
}

function input(overrides: Partial<TestInput> & { paths: readonly string[] }): TestInput {
  const paths = overrides.paths
  return {
    visible: { first: 0, last: 0 },
    total: paths.length,
    materialized: [],
    lineCounts: uniformCounts(paths, 100),
    ...overrides,
  }
}

function applyPlan(materialized: readonly string[], plan: { fetch: string[]; evict: string[] }) {
  const next = new Set(materialized)
  for (const p of plan.evict) next.delete(p)
  for (const p of plan.fetch) next.add(p)
  return [...next]
}

describe('planWindow — empty input', () => {
  const cases = [
    {
      name: 'is a no-op with no files at all',
      run: () => {
        expect(
          planWindow({
            visible: { first: 0, last: 0 },
            total: 0,
            materialized: [],
            paths: [],
            lineCounts: {},
          }),
        ).toEqual({ fetch: [], evict: [] })
      },
    },
    {
      name: 'is a no-op when the file list is empty but something is still materialised',
      run: () => {
        expect(
          planWindow({
            visible: { first: 0, last: 0 },
            total: 0,
            materialized: ['stale.ts'],
            paths: [],
            lineCounts: {},
          }),
        ).toEqual({ fetch: [], evict: [] })
      },
    },
  ]

  it.each(cases)('$name', ({ run }) => run())
})

describe('planWindow — the fetch band', () => {
  const cases = [
    {
      name: 'fetches the visible band plus LOOKAHEAD_FILES on each side when nothing is materialised',
      run: () => {
        const paths = makePaths(100)
        const plan = planWindow(input({ paths, visible: { first: 20, last: 24 } }))

        expect(new Set(plan.fetch)).toEqual(new Set(paths.slice(14, 31)))
        expect(plan.fetch).toHaveLength(17)
        expect(plan.evict).toEqual([])
      },
    },
    {
      name: 'clamps the band at the head of the list',
      run: () => {
        const paths = makePaths(100)
        const plan = planWindow(input({ paths, visible: { first: 0, last: 1 } }))

        expect(new Set(plan.fetch)).toEqual(new Set(paths.slice(0, 8)))
      },
    },
    {
      name: 'clamps the band at the tail of the list',
      run: () => {
        const paths = makePaths(10)
        const plan = planWindow(input({ paths, visible: { first: 8, last: 9 } }))

        expect(new Set(plan.fetch)).toEqual(new Set(paths.slice(2, 10)))
      },
    },
    {
      name: 'does not refetch what is already materialised',
      run: () => {
        const paths = makePaths(100)
        const visible = { first: 20, last: 24 }
        const materialized = paths.slice(14, 31)

        const plan = planWindow(input({ paths, visible, materialized }))

        expect(plan.fetch).toEqual([])
        expect(plan.evict).toEqual([])
      },
    },
    {
      name: 'orders the fetch nearest-to-viewport first so on-screen files land first',
      run: () => {
        const paths = makePaths(100)
        const plan = planWindow(input({ paths, visible: { first: 20, last: 20 } }))

        expect(plan.fetch[0]).toBe('f20')
        expect(plan.fetch.slice(0, 3)).toEqual(['f20', 'f19', 'f21'])
        expect(plan.fetch.at(-1)).toBe('f26')
      },
    },
    {
      name: 'treats `total` as the authoritative item count when it is shorter than paths',
      run: () => {
        const paths = makePaths(10)
        const plan = planWindow(input({ paths, total: 3, visible: { first: 0, last: 0 } }))

        expect(new Set(plan.fetch)).toEqual(new Set(['f0', 'f1', 'f2']))
      },
    },
    {
      name: 'clamps an out-of-range viewport instead of producing garbage',
      run: () => {
        const paths = makePaths(5)
        const plan = planWindow(input({ paths, visible: { first: 99, last: 200 } }))

        expect(new Set(plan.fetch)).toEqual(new Set(paths))
      },
    },
  ]

  it.each(cases)('$name', ({ run }) => run())
})

describe('planWindow — eviction band', () => {
  const cases = [
    {
      name: 'evicts materialised files further than EVICT_BEYOND_FILES from the viewport',
      run: () => {
        const paths = makePaths(100)
        const materialized = ['f0', 'f29', 'f30', 'f70', 'f71', 'f99']

        const plan = planWindow(input({ paths, visible: { first: 50, last: 50 }, materialized }))

        expect(new Set(plan.evict)).toEqual(new Set(['f0', 'f29', 'f71', 'f99']))
      },
    },
    {
      name: 'evicts a materialised path that is no longer in the file list at all',
      run: () => {
        const paths = makePaths(10)
        const plan = planWindow(
          input({ paths, visible: { first: 0, last: 0 }, materialized: ['f0', 'gone.ts'] }),
        )

        expect(plan.evict).toEqual(['gone.ts'])
      },
    },
    {
      name: 'does not evict-then-refetch a file oscillating at the lookahead boundary',
      run: () => {
        const paths = makePaths(100)

        const first = planWindow(input({ paths, visible: { first: 30, last: 35 } }))
        expect(first.fetch).toContain('f24')
        const materialized = applyPlan([], first)

        const second = planWindow(input({ paths, visible: { first: 31, last: 36 }, materialized }))
        expect(second.evict).toEqual([])
        expect(second.fetch).toEqual(['f42'])

        const third = planWindow(
          input({
            paths,
            visible: { first: 30, last: 35 },
            materialized: applyPlan(materialized, second),
          }),
        )
        expect(third.fetch).toEqual([])
        expect(third.evict).toEqual([])
      },
    },
  ]

  it.each(cases)('$name', ({ run }) => run())
})

describe('planWindow — MAX_MATERIALIZED_FILES', () => {
  const cases = [
    {
      name: 'caps the materialised file count, evicting furthest-from-viewport first',
      run: () => {
        const paths = makePaths(60)
        const plan = planWindow(
          input({
            paths,
            visible: { first: 30, last: 31 },
            materialized: paths,
            lineCounts: uniformCounts(paths, 100),
          }),
        )

        const survivors = applyPlan(paths, plan)
        expect(survivors).toHaveLength(MAX_MATERIALIZED_FILES)
        expect(new Set(survivors)).toEqual(new Set(paths.slice(11, 51)))
        expect(plan.evict[0]).toBe('f0')
      },
    },
  ]

  it.each(cases)('$name', ({ run }) => run())
})

describe('planWindow — MAX_MATERIALIZED_LINES', () => {
  const cases = [
    {
      name: 'bites even when the file count is far under MAX_MATERIALIZED_FILES',
      run: () => {
        const paths = ['a.ts', 'b.ts', 'c.ts', 'd.ts']
        const plan = planWindow({
          visible: { first: 0, last: 0 },
          total: 4,
          materialized: paths,
          paths,
          lineCounts: uniformCounts(paths, 20_000),
        })

        expect(paths.length).toBeLessThan(MAX_MATERIALIZED_FILES)
        expect(plan.evict).toEqual(['d.ts'])
      },
    },
    {
      name: 'does not re-propose a file the line budget cannot afford',
      run: () => {
        const paths = ['a.ts', 'b.ts', 'c.ts', 'd.ts']
        const lineCounts = uniformCounts(paths, 20_000)

        const plan = planWindow({
          visible: { first: 0, last: 0 },
          total: paths.length,
          materialized: ['a.ts', 'b.ts', 'c.ts'],
          paths,
          lineCounts,
        })

        expect(plan.fetch).toEqual([])
      },
    },
    {
      name: 'counts a not-yet-fetched file against the budget before fetching it',
      run: () => {
        const paths = ['a.ts', 'b.ts', 'c.ts', 'd.ts', 'e.ts']
        const plan = planWindow({
          visible: { first: 0, last: 0 },
          total: paths.length,
          materialized: [],
          paths,
          lineCounts: uniformCounts(paths, 20_000),
        })

        expect(plan.fetch[0]).toBe('a.ts')
        expect(plan.fetch.length).toBeLessThan(paths.length)
        expect(plan.evict).toEqual([])
      },
    },
  ]

  it.each(cases)('$name', ({ run }) => run())
})

describe('planWindow — a visible file is never evicted', () => {
  const cases = [
    {
      name: 'keeps a single visible file that alone blows the line budget',
      run: () => {
        const paths = ['monster.js']
        const plan = planWindow({
          visible: { first: 0, last: 0 },
          total: 1,
          materialized: paths,
          paths,
          lineCounts: { 'monster.js': 500_000 },
        })

        expect(plan.evict).toEqual([])
      },
    },
    {
      name: 'keeps every visible file even when they collectively blow the budget',
      run: () => {
        const paths = ['a.ts', 'b.ts']
        const plan = planWindow({
          visible: { first: 0, last: 1 },
          total: 2,
          materialized: paths,
          paths,
          lineCounts: { 'a.ts': 50_000, 'b.ts': 50_000 },
        })

        expect(plan.evict).toEqual([])
      },
    },
    {
      name: 'evicts every off-screen file before touching a visible one',
      run: () => {
        const paths = makePaths(30)
        const plan = planWindow(
          input({
            paths,
            visible: { first: 0, last: 0 },
            materialized: paths,
            lineCounts: { ...uniformCounts(paths, 10_000) },
          }),
        )

        const survivors = applyPlan(paths, plan)
        expect(survivors).toContain('f0')
        expect(plan.evict).not.toContain('f0')
      },
    },
  ]

  it.each(cases)('$name', ({ run }) => run())
})

describe('planWindow — purity', () => {
  const cases = [
    {
      name: 'does not mutate its input',
      run: () => {
        const paths = makePaths(60)
        const materialized = [...paths]
        const lineCounts = uniformCounts(paths, 100)
        const arg: TestInput = {
          visible: { first: 30, last: 31 },
          total: paths.length,
          materialized,
          paths,
          lineCounts,
        }

        planWindow(arg)

        expect(materialized).toEqual(paths)
        expect(paths).toEqual(makePaths(60))
        expect(lineCounts).toEqual(uniformCounts(makePaths(60), 100))
      },
    },
  ]

  it.each(cases)('$name', ({ run }) => run())
})

describe('planWindow — a file larger than the entire budget', () => {
  const cases = [
    {
      name: 'still fetches a visible file whose ± count dwarfs MAX_MATERIALIZED_LINES',
      run: () => {
        const paths = ['monster.ts', 'next.ts']
        const plan = planWindow({
          visible: { first: 0, last: 0 },
          total: paths.length,
          materialized: [],
          paths,
          lineCounts: { 'monster.ts': 420_000, 'next.ts': 1_000 },
        })

        expect(plan.fetch).toContain('monster.ts')
      },
    },
    {
      name: 'never evicts that file while it is on screen',
      run: () => {
        const paths = ['monster.ts']
        const plan = planWindow({
          visible: { first: 0, last: 0 },
          total: 1,
          materialized: ['monster.ts'],
          paths,
          lineCounts: { 'monster.ts': 420_000 },
        })

        expect(plan.evict).toEqual([])
      },
    },
    {
      name: 'leaves room for the neighbours of two parts of a long file',
      run: () => {
        const paths = ['m1.ts', 'm2.ts', 's1.ts', 's2.ts']
        const plan = planWindow({
          visible: { first: 0, last: 1 },
          total: paths.length,
          materialized: [],
          paths,
          lineCounts: { 'm1.ts': 10_000, 'm2.ts': 10_000, 's1.ts': 500, 's2.ts': 500 },
        })

        expect(plan.fetch).toEqual(expect.arrayContaining(['m1.ts', 'm2.ts', 's1.ts', 's2.ts']))
      },
    },
  ]

  it.each(cases)('$name', ({ run }) => run())
})

describe('planWindow with viewed files', () => {
  const cases = [
    {
      name: 'never fetches a viewed file, even one on screen, and still fetches its neighbours',
      run: () => {
        const paths = makePaths(5)
        const plan = planWindow(
          input({ paths, visible: { first: 0, last: 2 }, viewed: new Set(['f1']) }),
        )

        expect(plan.fetch).toEqual(['f0', 'f2', 'f3', 'f4'])
      },
    },
    {
      name: 'evicts a viewed file that is held, wherever it is',
      run: () => {
        const paths = makePaths(5)
        const plan = planWindow(
          input({
            paths,
            visible: { first: 0, last: 0 },
            materialized: ['f0', 'f1'],
            viewed: new Set(['f0']),
          }),
        )

        expect(plan.evict).toEqual(['f0'])
        expect(plan.fetch).not.toContain('f0')
      },
    },
    {
      name: 'converges: applying the plan and re-planning changes nothing',
      run: () => {
        const paths = makePaths(30)
        const viewed = new Set(['f2', 'f9'])
        const first = planWindow(input({ paths, materialized: ['f2'], viewed }))
        const held = applyPlan(['f2'], first)
        expect(held).not.toContain('f2')
        expect(planWindow(input({ paths, materialized: held, viewed }))).toEqual({
          fetch: [],
          evict: [],
        })
      },
    },
  ]

  it.each(cases)('$name', ({ run }) => run())
})
