import { KEYBOARD, button, field, id } from '../driver/target.mjs'

const START = button('Start thread')
const NEW_PAPER = field('New thread')

export async function openNewThread(phone) {
  await phone.tap(id('new-thread'))
  await phone.see(NEW_PAPER)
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
  const thread = await agent.pickUp({ id: made, spaceId }, text)
  return { thread, added }
}
