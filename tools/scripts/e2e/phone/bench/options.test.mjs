import { describe, expect, test } from 'bun:test'
import { flowsFor, optionsFrom } from './options.mjs'

const FLOWS = [{ name: 'connect' }, { name: 'search' }]

describe('what the runner is told', () => {
  test('nothing: an iPhone and a computer here', () => {
    expect(optionsFrom([])).toEqual({
      udid: null,
      only: null,
      built: null,
      daemon: 'here',
      keeps: false,
    })
  })

  test('a device, some flows and docker', () => {
    const told = optionsFrom(['--device=A-1', '--only=connect,search', '--daemon=docker', '--keep'])
    expect(told).toMatchObject({
      udid: 'A-1',
      only: ['connect', 'search'],
      daemon: 'docker',
      keeps: true,
    })
  })

  test('any other computer is one that ssh knows', () => {
    expect(optionsFrom(['--daemon=me@studio.local']).daemon).toBe('me@studio.local')
  })

  test.each([
    ['--devices=A', 'unknown: --devices'],
    ['--family=iPad', 'unknown: --family'],
  ])('%s is refused', (arg, words) => {
    expect(() => optionsFrom([arg])).toThrow(words)
  })
})

describe('the flows that are played', () => {
  test.each([
    [null, ['connect', 'search']],
    [['search'], ['search']],
  ])('with --only=%p', (only, names) => {
    expect(flowsFor(FLOWS, { only }).map((flow) => flow.name)).toEqual(names)
  })

  test('a flow nobody wrote is refused', () => {
    expect(() => flowsFor(FLOWS, { only: ['fly'] })).toThrow('no flow is named fly')
  })
})
