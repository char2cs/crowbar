import { Agent } from '../computer/agent.mjs'
import { Household } from '../computer/household.mjs'

export const ATTIC = 'Attic'
export const DUSTY = 'Dust the beams'
const HOST = 'host-'

export async function furnish({ makeComputer }) {
  const computer = makeComputer()
  await computer.start()
  const agent = new Agent(computer)
  const spaceId = await new Household(computer, agent).space(ATTIC)
  await agent.rest({ spaceId }, DUSTY)
  return { computer, spaceId, told: await computer.code() }
}

export async function hostsOn(phone) {
  const { parts } = await phone.list()
  return parts.filter((part) => part.id.startsWith(HOST)).toSorted((a, b) => a.area.y - b.area.y)
}
