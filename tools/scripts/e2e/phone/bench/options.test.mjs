import { describe, expect, test } from 'bun:test'
import { flowsFor, optionsFrom } from './options.mjs'

const FLOWS = [{ name: 'connect' }, { name: 'widths', family: 'iPad' }]

describe('what the runner is told', () => {
  test('nothing: both devices and a computer here', () => {
    expect(optionsFrom([])).toEqual({
      udid: null,
      families: ['iPhone', 'iPad'],
      only: null,
      built: null,
      daemon: 'here',
      keeps: false,
    })
  })

  test('a device, some flows and docker', () => {
    const told = optionsFrom(['--device=A-1', '--only=connect,widths', '--daemon=docker', '--keep'])
    expect(told).toMatchObject({
      udid: 'A-1',
      only: ['connect', 'widths'],
      daemon: 'docker',
      keeps: true,
    })
  })

  test('any other computer is one that ssh knows', () => {
    expect(optionsFrom(['--daemon=me@studio.local']).daemon).toBe('me@studio.local')
  })

  test.each([
    ['--devices=A', 'unknown: --devices'],
    ['--family=iPod', '“iPod” is none of iPhone, iPad'],
  ])('%s is refused', (arg, words) => {
    expect(() => optionsFrom([arg])).toThrow(words)
  })
})

describe('the flows of a device', () => {
  test.each([
    ['iPhone', null, ['connect']],
    ['iPad', null, ['connect', 'widths']],
    ['iPad', ['widths'], ['widths']],
    ['iPhone', ['widths'], []],
  ])('%s with --only=%p', (family, only, names) => {
    expect(flowsFor(FLOWS, { only, family }).map((flow) => flow.name)).toEqual(names)
  })

  test('a flow nobody wrote is refused', () => {
    expect(() => flowsFor(FLOWS, { only: ['fly'], family: 'iPad' })).toThrow('no flow is named fly')
  })
})
