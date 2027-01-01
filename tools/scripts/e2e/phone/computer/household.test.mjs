import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import { join } from 'node:path'
import { Agent } from './agent.mjs'
import { HERE, computerOn } from './elsewhere/choice.mjs'
import { BRANCHES, FOLDERS, Household, QUESTION, SPACES, THREADS, threadOf } from './household.mjs'

const LONG = 300_000
let computer
let agent
let household

const threadsIn = (name) => computer.daemon.get(`/v1/spaces/${household.spaces[name]}/threads`)
const treeOf = (name) => computer.daemon.get(`/v1/spaces/${household.spaces[name]}/tree`)

beforeAll(async () => {
  computer = computerOn(process.env.CROWBAR_FLOW_DAEMON ?? HERE)
  await computer.start()
  agent = new Agent(computer)
  household = new Household(computer, agent)
  await household.moveIn()
}, LONG)

afterAll(() => computer.close({ keep: false }), LONG)

describe('what the phone finds on the computer', () => {
  test('two spaces, and folders three deep', async () => {
    const spaces = await computer.daemon.get('/v1/spaces')
    expect(spaces.map((space) => space.name).toSorted()).toEqual(SPACES.toSorted())
    const { folders } = await treeOf(SPACES[0])
    const parents = FOLDERS.map((name) => folders.find((one) => one.style.label === name).parentId)
    const above = [undefined, ...FOLDERS.slice(0, -1).map((name) => household.folders[name])]
    expect(parents).toEqual(above)
  })

  test('a repository with its branches', async () => {
    const labels = (await treeOf(SPACES[0])).folders.map((one) => one.style.label)
    for (const branch of BRANCHES) expect(labels).toContain(branch)
  })

  test.each([
    ['working', true],
    ['asking', true],
    ['failed', false],
    ['resting', false],
    ['finished', false],
  ])('a thread that is %s', async (name, isWorking) => {
    const found = await agent.thread(household.threads[name])
    expect([found.title, found.working]).toEqual([THREADS[name], isWorking])
  })

  test('a question that waits for the answer', async () => {
    const waiting = Symbol('waiting')
    const answer = await Promise.race([household.answered, Promise.resolve(waiting)])
    expect(answer).toBe(waiting)
    expect(QUESTION).toBeTruthy()
  })

  test.each([
    ['deep', FOLDERS.at(-1)],
    ['resting', null],
  ])('the place of the thread that is %s', async (name, folder) => {
    const place = await agent.placeOf(household.threads[name])
    expect(place).toBe(household.folders[folder] ?? '')
  })

  test('a thread that is carried into a folder and out of it', async () => {
    const { resting } = household.threads
    const path = `/v1/spaces/${resting.spaceId}/threads/${resting.id}/placement`
    for (const folder of [household.folders[FOLDERS[0]], '']) {
      const moved = agent.staysIn(resting, folder)
      const body = { parentId: folder, index: 0, requestId: crypto.randomUUID() }
      const answer = await computer.daemon.call('PATCH', path, body)
      expect(answer.ok).toBe(true)
      await moved
      expect(await agent.placeOf(resting)).toBe(folder)
    }
  })

  test.each(BRANCHES)('the thread of the branch %s, by its name', async (branch) => {
    const spaceId = household.spaces[SPACES[0]]
    const { id } = await household.folderFor(branch)
    const [found, ...others] = (await threadsIn(SPACES[0])).filter(
      (one) => one.title === threadOf(branch),
    )
    expect(others).toEqual([])
    expect(await agent.placeOf({ spaceId, id: found.id })).toBe(id)
    expect(found.working).toBe(false)
  })

  test('a message is counted as often as it was sent', async () => {
    expect(await agent.messages(household.threads.working)).toEqual([THREADS.working])
  })

  test('a message is told with its row and who sent it', async () => {
    const [message] = await agent.arrived(household.threads.working)
    expect(message).toMatchObject({ row: 1, text: THREADS.working, origin: 'crowbar' })
  })

  test(
    'a crowd of threads',
    async () => {
      const before = (await threadsIn(SPACES[1])).length
      await household.crowd(45)
      expect(await threadsIn(SPACES[1])).toHaveLength(before + 45)
    },
    LONG,
  )
})

describe('what a program on the computer writes', () => {
  const ear = () => join(computer.root, 'ear')

  test('is heard, once for each time', async () => {
    await computer.machine.makeEar(ear())
    for (const text of ['heron', 'tern']) {
      const [heard] = await Promise.all([
        computer.machine.hear(ear()),
        computer.machine.write(ear(), text),
      ])
      expect(heard).toBe(text)
    }
  })
})

describe('the way to the computer', () => {
  test('a link leads through the detour and pairs one phone', async () => {
    const link = new URL(await computer.link())
    expect(link.searchParams.getAll('a')).toEqual([`127.0.0.1:${computer.detour.port}`])
    const origin = `https://${link.searchParams.get('a')}`
    const answer = await fetch(`${origin}/v1/pair`, {
      method: 'POST',
      tls: { rejectUnauthorized: false },
      body: JSON.stringify({ code: link.searchParams.get('c'), name: 'Phone' }),
    })
    expect(answer.status).toBe(200)
    expect((await computer.devices()).map((device) => device.name)).toEqual(['Phone'])
    await computer.forgetDevices()
    expect((await computer.devices()).filter((device) => !device.revokedAt)).toEqual([])
  })

  test(
    'it sleeps, wakes and still has everything',
    async () => {
      const before = (await threadsIn(SPACES[0])).length
      await computer.sleep()
      await computer.wake()
      expect(await threadsIn(SPACES[0])).toHaveLength(before)
    },
    LONG,
  )
})
