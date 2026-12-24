import { execFileSync } from 'node:child_process'
import { appendFileSync, mkdirSync } from 'node:fs'
import { join } from 'node:path'
import { REPO_ROOT } from '../../e2e/lib/instance.mjs'
import { STUB_PROVIDER_ID } from '../../e2e/lib/stub-provider.mjs'
import { until } from '../../e2e/lib/wait.mjs'

export function git(cwd, ...args) {
  const env = { ...process.env, GIT_CEILING_DIRECTORIES: join(cwd, '..') }
  for (const key of Object.keys(env))
    if (key.startsWith('GIT_') && key !== 'GIT_CEILING_DIRECTORIES') delete env[key]
  return execFileSync('git', args, { cwd, env, encoding: 'utf8', maxBuffer: 64 * 1024 * 1024 })
}

export function createCloneFixture(runDir) {
  const origin = join(runDir, 'remotes', 'github.com', 'meter', 'crowbar-fixture.git')
  const projectDir = join(runDir, 'project')
  const repoDir = join(projectDir, 'crowbar-fixture')
  const sibling = join(runDir, 'sibling')
  const pusher = join(runDir, 'pusher')
  mkdirSync(projectDir, { recursive: true })
  const head = git(REPO_ROOT, 'rev-parse', 'HEAD').trim()
  mkdirSync(origin, { recursive: true })
  git(runDir, 'init', '--quiet', '--bare', '-b', 'main', origin)
  git(REPO_ROOT, 'push', '--quiet', origin, `${head}:refs/heads/main`)
  git(projectDir, 'clone', '--quiet', origin, repoDir)
  git(repoDir, 'checkout', '--quiet', '-b', 'meter-home')
  git(repoDir, 'worktree', 'add', '--quiet', '-b', 'meter-sibling', sibling)
  git(runDir, 'clone', '--quiet', origin, pusher)
  for (const dir of [repoDir, pusher]) {
    git(dir, 'config', 'user.name', 'Meter')
    git(dir, 'config', 'user.email', 'meter@crowbar.local')
  }
  const files = git(repoDir, 'ls-files', '-z').split('\0').filter(Boolean).length
  return { origin, projectDir, repoDir, sibling, pusher, files }
}

export function advanceOrigin(fx, label) {
  appendFileSync(join(fx.pusher, 'METER.md'), `${label}\n`)
  git(fx.pusher, 'add', 'METER.md')
  git(fx.pusher, 'commit', '--quiet', '-m', `meter: ${label}`)
  git(fx.pusher, 'push', '--quiet', 'origin', 'HEAD:main')
}

export async function importRepository(daemon, fx) {
  const spaceId = (await daemon.post('/v1/spaces', { name: 'meter', path: fx.projectDir })).id
  await daemon.post('/v1/ext/git/action', {
    id: 'git.add-repo',
    origin: 'user',
    spaceId,
    values: { path: fx.repoDir, name: 'crowbar-fixture' },
  })
  const folder = await until('git to own the fixture repo', () =>
    folderOf(daemon, spaceId, (f) => f.path === fx.repoDir),
  )
  return { spaceId, folderId: folder.id }
}

export async function startBranchThread(daemon, repository, branch) {
  const { spaceId, folderId } = repository
  await daemon.post(`/v1/spaces/${spaceId}/threads`, {
    id: crypto.randomUUID(),
    folder: folderId,
    provider: STUB_PROVIDER_ID,
    prompt: 'meter',
    footers: [
      { ext: 'git', submit: 'git.new-thread', values: { where: 'new-branch', name: branch } },
    ],
  })
  const folder = await until(`the worktree of ${branch}`, () =>
    folderOf(
      daemon,
      spaceId,
      (f) => f.state.kind === 'ready' && f.style.label === branch && f.path,
    ),
  )
  return folder.path
}

async function folderOf(daemon, spaceId, matches) {
  const tree = await daemon.get(`/v1/spaces/${spaceId}/tree`)
  return tree.folders.find(matches) ?? null
}
