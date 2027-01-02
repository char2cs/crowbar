import { SPACES, THREADS } from '../../computer/household.mjs'
import { middleOf } from '../../driver/phone.mjs'
import { KEYBOARD, button, id, row, words } from '../../driver/target.mjs'
import { assertEqual } from '../../../lib/wait.mjs'
import {
  CARD,
  LOWER,
  NEW_THREAD,
  RAISE,
  SEARCH,
  WAITING,
  WORKING,
  cardHas,
  lower,
  partsOnTheCard,
  raiseByHand,
  raiseByTheChevron,
  rowsOnTheCard,
  running,
  runningAs,
  swipeOnTheCard,
} from '../../moves/card.mjs'
import { chosenSpace, connectByLink, start } from '../../moves/connect.mjs'
import { ATTIC, DUSTY, furnish, hostsOn } from '../../moves/hosts.mjs'
import { tapTheStatusBar } from '../../moves/status-bar.mjs'
import { THREAD_BACK, inThread, openHosts, placesOf, scrollOn } from '../../moves/walk.mjs'

const [STUDIO, GARDEN] = SPACES
const CELLAR = 'Cellar'
const BOTTLES = 'Count the bottles'
const MORE = ['Rake the gravel', 'Fold the chairs', 'Oil the hinges']
const LOGS = Array.from({ length: 12 }, (_, at) => `Stack the log ${at + 1}`)
const A_HIT = 'gate'
const NO_HIT = 'zebra'
const DONE = 'It is done.'
const ROWS = 4
const A_TAP = 0.06
const WAITS = `${THREADS.asking}: ${WAITING}`
const WORKS = `${THREADS.working}: ${WORKING}`

export default {
  name: 'running',
  minutes: 8,
  async run(scene) {
    const { phone, agent, household } = scene
    const cellar = { spaceId: await household.space(CELLAR) }
    const below = await agent.start(cellar, BOTTLES)
    await start(scene)
    await cardHas(phone, [WAITS, WORKS])
    const more = await startMore(scene)
    await isRaised(phone)
    await searches(phone)
    await opensAThread(scene)
    await pagesTheSpaces(scene)
    const logs = await tapsTheStatusBar(scene)
    await endsOneByOne(scene, [...more, ...logs, household.threads.asking], below)
    await closesWithTheComputer(scene)
    await goesWithTheComputer(scene)
  },
}

async function begin({ agent, household }, titles) {
  const studio = { spaceId: household.spaces[STUDIO] }
  const begun = []
  for (const title of titles) begun.push(await agent.start(studio, title))
  return begun
}

async function startMore(scene) {
  const { phone } = scene
  phone.step('more than three are at work')
  const more = await begin(scene, MORE)
  await phone.see(running('2 more running'))
  const rows = rowsOnTheCard(await phone.list())
  assertEqual([rows.length, rows[0]], [ROWS, WAITS], 'three and the rest, the one that waits first')
  return more
}

async function isRaised(phone) {
  phone.step('the chevron raises the card and lowers it')
  await raiseByTheChevron(phone)
  for (const title of [THREADS.working, ...MORE, BOTTLES]) await phone.see(running(title))
  await lower(phone)
  await phone.seeGone(running(BOTTLES))
  phone.step('a finger pulls it up')
  await raiseByHand(phone)
}

async function searches(phone) {
  phone.step('search the working threads')
  await phone.tap(SEARCH)
  await phone.see(KEYBOARD)
  await phone.type(A_HIT)
  await phone.seeGone(running(THREADS.working))
  await phone.see(running(THREADS.asking))
  await phone.erase(A_HIT.length)
  await phone.see(running(THREADS.working))
  await phone.type(NO_HIT)
  await phone.see(words(`No working thread matches “${NO_HIT}”.`))
  await phone.seeGone(running(THREADS.asking))
  await phone.erase(NO_HIT.length)
  await phone.see(running(THREADS.asking))
}

async function opensAThread({ phone, household }) {
  phone.step('open a thread from the card, and find the card as it was')
  await phone.tap(running(THREADS.asking))
  await phone.see(inThread(THREADS.asking))
  await phone.seeGone(CARD)
  await phone.tap({ says: 'Allow', role: 'button' })
  assertEqual((await household.answered).status, 200, 'the agent has its answer')
  await phone.tap(THREAD_BACK)
  await phone.see(LOWER)
  await phone.see(SEARCH)
  await phone.see(runningAs(THREADS.asking, WORKING))
  await lower(phone)
}

async function pagesTheSpaces({ phone, household }) {
  phone.step('a swipe on the closed card turns to the next space')
  await swipeOnTheCard(phone, 'left')
  await phone.see(chosenSpace(household.spaces[GARDEN]))
  await cardHas(phone, [`6 in ${STUDIO} and ${CELLAR}`])
  await swipeOnTheCard(phone, 'right')
  await phone.see(chosenSpace(household.spaces[STUDIO]))
}

async function tapsTheStatusBar(scene) {
  const { phone } = scene
  phone.step('a tap on the status bar brings the card’s list to its top, and then closes the card')
  const logs = await begin(scene, LOGS)
  await phone.see(running(`${MORE.length + LOGS.length - 1} more running`))
  await scrollOn(phone)
  const tree = placesOf(await phone.list())
  await raiseByTheChevron(phone)
  const [top] = partsOnTheCard(await phone.list())
  await phone.pull('up')
  await phone.seeGone(running(top.label))
  await tapTheStatusBar(phone)
  await phone.see(running(top.label))
  await phone.see(LOWER)
  await tapTheStatusBar(phone)
  await phone.see(RAISE)
  await phone.seeGone(SEARCH)
  assertEqual(placesOf(await phone.list()), tree, 'the tree beneath the card stands where it stood')
  await tapTheStatusBar(phone)
  return logs
}

async function endsOneByOne({ phone, agent, household }, most, below) {
  for (const thread of most) await agent.finish(thread, DONE)
  await cardHas(phone, [WORKS])
  await agent.finish(household.threads.working, DONE)
  await cardHas(phone, [`1 in ${CELLAR}`])
  await agent.finish(below, DONE)
  await cardHas(phone, [])
  await phone.see(NEW_THREAD)
  await raiseByTheChevron(phone)
  await phone.see(words('Nothing is running.'))
  await lower(phone)
}

async function closesWithTheComputer(scene) {
  const { phone } = scene
  phone.step('another computer closes the card')
  const attic = await furnish(scene)
  await connectByLink(scene, await attic.computer.link())
  await phone.tap(button(`Open ${ATTIC}`))
  await phone.see(chosenSpace(attic.spaceId))
  await phone.see(row(DUSTY))
  if (!(await phone.has(id('rail-settings')))) await openHosts(phone)
  const [first] = await hostsOn(phone)
  await raiseByHand(phone)
  await phone.move([{ speed: 1, points: [{ ...middleOf(first), lies: A_TAP }] }])
  await phone.see(row(THREADS.resting))
  await phone.seeGone(LOWER)
  await phone.seeGone(SEARCH)
  await phone.see(RAISE)
}

async function goesWithTheComputer({ phone, computer }) {
  phone.step('a computer that is away has no card')
  await computer.sleep()
  await phone.seeGone(CARD)
  await phone.see(row(THREADS.resting))
  await computer.wake()
  await phone.see(CARD)
}
