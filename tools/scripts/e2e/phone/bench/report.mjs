import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { lastWordsOf, mainThreadIn } from './silence.mjs'

const STEPS_TOLD = 12

export async function reportFailure({ folder, error, scene, log }) {
  mkdirSync(folder, { recursive: true })
  const { phone, simulator } = scene
  const steps = [...phone.said]
  const silence = phone.link.gone ? await silenceOf(simulator, { folder, log }) : []
  const screen = await seenBy(phone)
  await phone
    .picture(join(folder, 'screen.png'))
    .catch(() => simulator.picture(join(folder, 'screen.png')))
    .catch((lost) => writeFileSync(join(folder, 'no-picture.txt'), lost.message))
  await simulator
    .keepState(join(folder, 'app'))
    .catch((lost) => writeFileSync(join(folder, 'no-app-state.txt'), lost.message))
  writeFileSync(join(folder, 'steps.txt'), `${steps.join('\n')}\n`)
  writeFileSync(join(folder, 'screen.txt'), `${screen}\n`)
  writeFileSync(join(folder, 'error.txt'), `${error.stack ?? error}\n`)
  return storyOf({ error, steps, silence, screen, folder })
}

export function storyOf({ error, steps, silence = [], screen, folder }) {
  const before = steps.slice(-STEPS_TOLD - 1, -1)
  return [
    `failed: ${error.message}`,
    'steps before it:',
    ...before.map((step) => `  ${step}`),
    ...silence,
    'on the screen:',
    ...screen.split('\n').map((line) => `  ${line}`),
    `picture, logs and the app’s state: ${folder}`,
  ].join('\n')
}

export function tableOf({ area, parts }) {
  const lines = parts.map((part) => {
    const said = [
      part.role,
      `“${part.label}”`,
      part.id && `[${part.id}]`,
      part.value,
      ...part.states,
    ]
    return `${placeOf(part.area)}  ${said.filter(Boolean).join(' ')}`
  })
  return [`${placeOf(area)}  the screen`, ...lines].join('\n')
}

async function silenceOf(simulator, { folder, log }) {
  const file = join(folder, 'app-sample.txt')
  await simulator
    .sample(file)
    .catch((lost) => writeFileSync(join(folder, 'no-app-sample.txt'), lost.message))
  const textOf = (name) => (existsSync(name) ? readFileSync(name, 'utf8') : '')
  return [
    `the driver did last (${log}):`,
    ...lastWordsOf(textOf(log)),
    `the app’s main thread was at (${file}):`,
    ...mainThreadIn(textOf(file)),
  ]
}

async function seenBy(phone) {
  const look = async (name) => tableOf(await phone[name]())
  const lost = (error) => `unknown: ${error.message}`
  const app = await look('list').catch(lost)
  const system = await look('alerts').catch(lost)
  return `${app}\niOS asks:\n${system}`
}

function placeOf({ x, y, width, height }) {
  const [left, top, across, down] = [x, y, width, height].map(Math.round)
  return `${left},${top} ${across}×${down}`.padEnd(18)
}
