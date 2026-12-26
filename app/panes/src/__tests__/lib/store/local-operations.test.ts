import { beforeEach, describe, expect, it } from 'vitest'
import type { Operation } from '@/core/entities/operation/operation'
import {
  forgetLocalOperation,
  forgetUnstreamedReplies,
  useLocalOperationsStore,
} from '@/lib/store/local-operations'

function op(id: string, version: number, origin: 'local' | 'remote'): Operation {
  return { id, version, local: origin === 'local' || undefined } as unknown as Operation
}

type Ops = Record<string, Operation>

function held(): string[] {
  return Object.keys(useLocalOperationsStore.getState().ops).sort()
}

describe('local operations', () => {
  beforeEach(() => useLocalOperationsStore.setState({ ops: {} }))

  it.each([
    {
      name: 'drops a local operation at any version',
      entry: op('a', 5, 'local'),
      version: 1,
      left: [],
    },
    { name: 'drops a reply that is not newer', entry: op('a', 1, 'remote'), version: 1, left: [] },
    {
      name: 'keeps a reply newer than the version',
      entry: op('a', 2, 'remote'),
      version: 1,
      left: ['a'],
    },
  ])('forgetLocalOperation $name', ({ entry, version, left }) => {
    useLocalOperationsStore.setState({ ops: { a: entry } })
    forgetLocalOperation('a', version)
    expect(held()).toEqual(left)
  })

  it.each([
    {
      name: 'keeps unknown ids untouched',
      ops: { a: op('a', 1, 'remote') },
      id: 'missing',
      left: ['a'],
    },
  ])('forgetLocalOperation $name', ({ ops, id, left }) => {
    useLocalOperationsStore.setState({ ops })
    forgetLocalOperation(id, 1)
    expect(held()).toEqual(left)
  })

  it.each([
    {
      name: 'drops replies the stream no longer holds, keeping local and streamed ones',
      ops: { a: op('a', 1, 'remote'), b: op('b', 1, 'remote'), c: op('c', 1, 'local') } as Ops,
      streamed: ['b'],
      left: ['b', 'c'],
    },
    {
      name: 'changes nothing when every reply is streamed',
      ops: { a: op('a', 1, 'remote') } as Ops,
      streamed: ['a'],
      left: ['a'],
    },
  ])('forgetUnstreamedReplies $name', ({ ops, streamed, left }) => {
    useLocalOperationsStore.setState({ ops })
    forgetUnstreamedReplies((id) => streamed.includes(id))
    expect(held()).toEqual(left)
  })
})
