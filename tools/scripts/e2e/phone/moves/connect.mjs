import { SPACES } from '../computer/household.mjs'
import { KEYBOARD, button, id, title } from '../driver/target.mjs'

export const WELCOME = title('The IDE where agents do the heavy lifting.')
export const HERE = '127.0.0.1'
const ADDRESS = title('What’s its address?')

export const nameIn = (link) => new URL(link).searchParams.get('n')

export const chosenSpace = (spaceId) => ({
  id: `space ${spaceId}`,
  state: 'selected',
})

export async function start(scene, space = SPACES[0]) {
  await scene.phone.launch()
  await scene.phone.see(WELCOME)
  await connectByLink(scene, await scene.computer.link())
  await openSpace(scene, space)
}

export async function connectByLink(scene, link) {
  await followLink(scene, link)
  await scene.phone.see(title(`${nameIn(link)} is connected`))
}

export async function followLink({ phone, simulator }, link) {
  phone.step('open the link of the computer’s code')
  await simulator.open(link)
  await phone.see(`Connect to ${nameIn(link)}?`)
  await phone.tap(button('Connect'))
}

export async function openSpace({ phone, computer, household }, space) {
  const chosen = chosenSpace(household.spaces[space])
  const listed = await computer.daemon.get('/v1/spaces')
  const place = listed.findIndex((one) => one.name === space)
  await phone.see(button(`Open ${listed[0].name}`))
  for (const { name } of listed.slice(1, place + 1)) {
    await phone.slide('left')
    await phone.see(button(`Open ${name}`))
  }
  await phone.see(chosen)
  await phone.tap(button(`Open ${space}`))
  await phone.see('Hosts, theme and settings')
  await phone.see(chosen)
}

export async function pairedPhones(computer) {
  const devices = await computer.devices()
  return devices.filter((device) => !device.revokedAt).length
}

export async function typeAddress(phone, address) {
  await phone.see(ADDRESS)
  await phone.see(KEYBOARD)
  await phone.type(address)
  await phone.see({ id: 'address', value: address })
  await phone.tap(id('continue'))
}

export async function comeToTheCode(phone, { computer, serverFingerprint }) {
  await typeAddress(phone, `${HERE}:${computer.detour.port}`)
  await phone.see(title('Is this the one?'))
  const digits = serverFingerprint.split(':').slice(1).join(':').trim()
  await phone.see({ id: 'fingerprint', label: digits })
  await phone.tap(id('matches'))
  await phone.see(title('Now the code'))
  await phone.see(KEYBOARD)
}
