import { join } from 'node:path'
import { addBranchThread, addRepository, folderOf } from '../../lib/repository.mjs'

export const SPACES = ['Studio', 'Garden']
export const FOLDERS = ['Plans', 'Summer', 'July']
export const REPOSITORY = 'lighthouse'
export const BRANCHES = ['lamp', 'stairs']
export const THREADS = {
  deep: 'Count the swallows',
  resting: 'Paint the fence',
  elsewhere: 'Water the tomatoes',
  working: 'Sweep the yard',
  asking: 'Open the gate',
  failed: 'Carry the ladder',
  finished: 'Name the boats',
}
export const QUESTION = 'rm -r leaves'
export const ANSWER = 'The sailing boat is Heron.'
export const FAILURE = 'The ladder is too heavy'
export const threadOf = (branch) => `Mend the ${branch}`
const MENDED = 'It is as good as new.'
const FILES = {
  'README.md': '# Lighthouse\n',
  'src/lamp.txt': 'bright\n',
  'src/stairs.txt': '199\n',
}
const AT_ONCE = 20

export class Household {
  constructor(computer, agent) {
    this.computer = computer
    this.agent = agent
    this.spaces = {}
    this.threads = {}
    this.folders = {}
    this.branches = {}
  }

  get daemon() {
    return this.computer.daemon
  }

  async moveIn() {
    for (const name of SPACES) this.spaces[name] = await this.space(name)
    const [studio, garden] = SPACES.map((name) => ({
      spaceId: this.spaces[name],
    }))
    const deepest = await this.folderIn(studio, FOLDERS)
    this.threads.deep = await this.agent.rest(deepest, THREADS.deep)
    this.threads.resting = await this.agent.rest(studio, THREADS.resting)
    this.threads.elsewhere = await this.agent.rest(garden, THREADS.elsewhere)
    await this.keepBusy(studio)
    this.repository = await this.clone(studio, REPOSITORY)
    for (const branch of BRANCHES) await this.branch(branch)
  }

  async space(name) {
    const path = join(this.computer.folder, name.toLowerCase())
    await this.computer.machine.makeFolder(path)
    const { id } = await this.daemon.post('/v1/spaces', { name, path })
    await this.computer.news.follow(`space:${id}`)
    return id
  }

  async folderIn(place, names) {
    const [name, ...rest] = names
    if (!name) return place
    const { spaceId, folderId } = place
    const made = { name, parentId: folderId ?? '' }
    const { id } = await this.daemon.post(`/v1/spaces/${spaceId}/folders`, made)
    this.folders[name] = id
    return this.folderIn({ spaceId, folderId: id }, rest)
  }

  async keepBusy(place) {
    const { agent, threads } = this
    threads.working = await agent.start(place, THREADS.working)
    threads.asking = await agent.start(place, THREADS.asking)
    threads.failed = await agent.start(place, THREADS.failed)
    threads.finished = await agent.start(place, THREADS.finished)
    await agent.finish(threads.finished, ANSWER)
    this.answered = agent.ask(threads.asking, QUESTION)
    await agent.fail(threads.failed, FAILURE)
  }

  async clone({ spaceId }, name) {
    const path = join(this.computer.folder, SPACES[0].toLowerCase(), name)
    await plant(this.computer.machine, path)
    await addRepository(this.daemon, spaceId, { path, name })
    const folder = await this.computer.news.until(`own the repository ${name}`, () =>
      folderOf(this.daemon, spaceId, (one) => one.path === path),
    )
    return { spaceId, folderId: folder.id }
  }

  async branch(branch) {
    const { repository, daemon, agent } = this
    const { spaceId } = repository
    const prompt = threadOf(branch)
    const { id } = await addBranchThread(daemon, repository, {
      branch,
      prompt,
    })
    const isReady = ({ state, style, path }) =>
      state.kind === 'ready' && style.label === branch && path
    const folder = await this.computer.news.until(`have the branch ${branch}`, () =>
      folderOf(daemon, spaceId, isReady),
    )
    this.branches[branch] = folder.id
    await agent.finish(await agent.pickUp({ id, spaceId }, prompt), MENDED)
    return folder
  }

  folderFor(branch) {
    const id = this.branches[branch]
    return folderOf(this.daemon, this.repository.spaceId, (one) => one.id === id)
  }

  async crowd(count) {
    const place = { spaceId: this.spaces[SPACES[1]] }
    const titles = Array.from({ length: count }, (_, at) => `Seedling ${at + 1}`)
    while (titles.length)
      await Promise.all(titles.splice(0, AT_ONCE).map((title) => this.agent.rest(place, title)))
  }
}

async function plant(machine, path) {
  for (const [name, text] of Object.entries(FILES)) await machine.write(join(path, name), text)
  await machine.git(path, 'init', '--quiet', '-b', 'main')
  await machine.git(path, 'config', 'user.name', 'Keeper')
  await machine.git(path, 'config', 'user.email', 'keeper@crowbar.local')
  await machine.git(path, 'add', '.')
  await machine.git(path, 'commit', '--quiet', '-m', 'Build the lighthouse')
}
