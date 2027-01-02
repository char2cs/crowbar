import { KEYBOARD, button, field, id, row, says } from '../driver/target.mjs'
import { NEW_THREAD } from './card.mjs'
import { bring } from './walk.mjs'

const START = button('Start thread')
const PICKER = says('Agent: E2E Stub')
const BESIDE_IT = id('2 New thread')
const NEW_PAPER = field('New thread')

export async function openNewThread(phone) {
  await phone.tap(NEW_THREAD)
  await phone.see(NEW_PAPER)
}

export async function openNewThreadBeside(phone, title) {
  await bring(phone, row(title))
  await phone.hold(row(title))
  await phone.see(BESIDE_IT)
  await phone.tap(BESIDE_IT)
  await phone.see(NEW_PAPER)
}

export const chosenModel = (model) => says(`model ${model}`)

export async function chooseTheModel(phone, model) {
  phone.step(`choose the model ${model}`)
  await phone.see(PICKER)
  await phone.tap(PICKER)
  await phone.see(id(model))
  await phone.tap(id(model))
  await phone.seeGone(id(model))
  await phone.see(chosenModel(model))
}

export async function sendFirst(scene, spaceId, text) {
  const { phone, computer, agent } = scene
  const listed = () => computer.daemon.get(`/v1/spaces/${spaceId}/threads`)
  const before = new Set((await listed()).map((thread) => thread.id))
  const added = async () => (await listed()).filter((thread) => !before.has(thread.id))
  await phone.tap(NEW_PAPER)
  await phone.see(KEYBOARD)
  await phone.type(text)
  await phone.see({ ...NEW_PAPER, value: text })
  await phone.tap(START)
  await phone.seeGone(NEW_PAPER)
  const [{ id: made }] = await computer.news.until('start the new thread', async () => {
    const all = await added()
    return all.length ? all : null
  })
  const kept = await computer.news.until('keep the first message', async () => {
    const [first] = await agent.arrived({ id: made, spaceId })
    return first
  })
  const thread = await agent.pickUp({ id: made, spaceId }, kept.text)
  return { thread, added }
}
