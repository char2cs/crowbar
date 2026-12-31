import { SPACES } from '../computer/household.mjs'
import { STILL } from '../driver/phone.mjs'
import { button, title } from '../driver/target.mjs'

export const WELCOME = title('The IDE where agents do the heavy lifting.')

const nameIn = (link) => new URL(link).searchParams.get('n')

export async function start(scene) {
  await scene.phone.launch()
  await scene.phone.see(WELCOME)
  await connectByLink(scene, await scene.computer.link())
  await openSpace(scene, SPACES[0])
}

export async function connectByLink({ phone, simulator }, link) {
  const name = nameIn(link)
  phone.step('open the link of the computer’s code')
  await simulator.open(link)
  await phone.see(`Connect to ${name}?`)
  await phone.tap(button('Connect'), STILL)
  await phone.see(title(`${name} is connected`))
}

export async function openSpace({ phone, computer, household }, space) {
  const chosen = { id: `space ${household.spaces[space]}`, state: 'selected' }
  const listed = await computer.daemon.get('/v1/spaces')
  const place = listed.findIndex((one) => one.name === space)
  for (const { name } of listed.slice(1, place + 1)) {
    await phone.slide('left')
    await phone.see(button(`Open ${name}`))
  }
  await phone.see(chosen)
  await phone.tap(button(`Open ${space}`), STILL)
  await phone.see('Hosts, theme and settings')
  await phone.see(chosen)
}
