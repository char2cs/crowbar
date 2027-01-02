import { HERE } from '../computer/elsewhere/choice.mjs'

const KNOWN = ['device', 'only', 'built', 'daemon', 'keep']

export function optionsFrom(args) {
  const given = Object.fromEntries(args.map(split))
  const unknown = Object.keys(given).filter((name) => !KNOWN.includes(name))
  if (unknown.length)
    throw new Error(`unknown: --${unknown.join(', --')}; known: --${KNOWN.join(', --')}`)
  return {
    udid: given.device ?? null,
    only: given.only?.split(',') ?? null,
    built: given.built ?? null,
    daemon: given.daemon ?? HERE,
    keeps: given.keep === 'true',
  }
}

export function flowsFor(flows, { only }) {
  const names = flows.map((flow) => flow.name)
  const unknown = (only ?? []).filter((name) => !names.includes(name))
  if (unknown.length)
    throw new Error(`no flow is named ${unknown.join(', ')}; known: ${names.join(', ')}`)
  return flows.filter((flow) => !only || only.includes(flow.name))
}

function split(arg) {
  const [name, value = 'true'] = arg.replace(/^--/, '').split('=')
  return [name, value]
}
