import { beforeEach, describe, expect, it } from 'vitest'
import type { ExtensionContribution } from '@/core/entities/extension/extension-contribution'
import { extensionStore } from '@/core/entities/extension/extension-store'

const store = () => extensionStore.getState()

const badge = (owner: string) => ({
  owner,
  surface: 'row.badges',
  kind: 'badge' as const,
  data: null,
})

const decorations = (...owners: string[]) => ({ thread: { t1: owners.map(badge) } })

const contributions = (...ids: string[]) => ids.map((id) => ({ id }) as ExtensionContribution)

const drawn = (hostId = 'local', spaceId = 's1') =>
  store().hosts[hostId]?.spaces[spaceId]?.thread?.t1?.map((d) => d.owner)

beforeEach(() => extensionStore.setState(extensionStore.getInitialState(), true))

describe('the order owners are drawn in', () => {
  it('follows the contributions whichever of the two is heard first, and when they change', () => {
    store().keepDecorations('local', 's1', decorations('lint', 'git'))
    store().keepContributions('local', contributions('git', 'lint'))
    store().keepDecorations('local', 's2', decorations('lint', 'git'))

    expect(drawn()).toEqual(['git', 'lint'])
    expect(drawn('local', 's2')).toEqual(['git', 'lint'])

    store().keepContributions('local', contributions('lint', 'git'))
    expect(drawn()).toEqual(['lint', 'git'])
    expect(drawn('local', 's2')).toEqual(['lint', 'git'])
  })
})

describe('forgetting', () => {
  beforeEach(() => {
    for (const hostId of ['local', 'h1']) {
      store().keepDecorations(hostId, 's1', decorations(hostId))
      store().keepDecorations(hostId, 's2', decorations(hostId))
    }
  })

  it.each([
    {
      name: 'drops one Space of one host',
      forget: () => store().forgetSpace('local', 's1'),
      left: [undefined, ['local'], ['h1']],
    },
    {
      name: 'drops a whole host, and a Space of a dropped host does not bring it back',
      forget: () => {
        store().forgetHost('h1')
        store().forgetSpace('h1', 's1')
      },
      left: [['local'], ['local'], undefined],
    },
  ])('$name', ({ forget, left }) => {
    forget()

    expect([drawn(), drawn('local', 's2'), drawn('h1')]).toEqual(left)
  })
})
