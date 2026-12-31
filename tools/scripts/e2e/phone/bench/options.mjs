const FAMILIES = ['iPhone', 'iPad']
const COMPUTERS = ['here', 'docker']
const KNOWN = ['device', 'family', 'only', 'built', 'daemon', 'keep']

export function optionsFrom(args) {
  const given = Object.fromEntries(args.map(split))
  const unknown = Object.keys(given).filter((name) => !KNOWN.includes(name))
  if (unknown.length)
    throw new Error(`unknown: --${unknown.join(', --')}; known: --${KNOWN.join(', --')}`)
  return {
    udid: given.device ?? null,
    families: given.family ? [oneOf(given.family, FAMILIES)] : FAMILIES,
    only: given.only?.split(',') ?? null,
    built: given.built ?? null,
    daemon: oneOf(given.daemon ?? COMPUTERS[0], COMPUTERS),
    keeps: given.keep === 'true',
  }
}

export function flowsFor(flows, { only, family }) {
  const names = flows.map((flow) => flow.name)
  const unknown = (only ?? []).filter((name) => !names.includes(name))
  if (unknown.length)
    throw new Error(`no flow is named ${unknown.join(', ')}; known: ${names.join(', ')}`)
  const wanted = flows.filter((flow) => !only || only.includes(flow.name))
  return wanted.filter((flow) => !flow.family || flow.family === family)
}

function split(arg) {
  const [name, value = 'true'] = arg.replace(/^--/, '').split('=')
  return [name, value]
}

function oneOf(value, known) {
  if (known.includes(value)) return value
  throw new Error(`“${value}” is none of ${known.join(', ')}`)
}
