import { execFileSync } from 'node:child_process'
import { appendFileSync, mkdirSync } from 'node:fs'
import { join } from 'node:path'
import { REPO_ROOT } from '../../e2e/lib/instance.mjs'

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
  const featureDir = join(runDir, 'feature')
  const pusher = join(runDir, 'pusher')
  mkdirSync(projectDir, { recursive: true })
  const head = git(REPO_ROOT, 'rev-parse', 'HEAD').trim()
  mkdirSync(origin, { recursive: true })
  git(runDir, 'init', '--quiet', '--bare', '-b', 'main', origin)
  git(REPO_ROOT, 'push', '--quiet', origin, `${head}:refs/heads/main`)
  git(projectDir, 'clone', '--quiet', origin, repoDir)
  git(repoDir, 'checkout', '--quiet', '-b', 'meter-home')
  git(repoDir, 'worktree', 'add', '--quiet', '-b', 'meter-sibling', sibling)
  git(repoDir, 'worktree', 'add', '--quiet', '-b', 'meter-feature', featureDir)
  git(runDir, 'clone', '--quiet', origin, pusher)
  for (const dir of [repoDir, pusher]) {
    git(dir, 'config', 'user.name', 'Meter')
    git(dir, 'config', 'user.email', 'meter@crowbar.local')
  }
  const files = git(repoDir, 'ls-files', '-z').split('\0').filter(Boolean).length
  return { origin, projectDir, repoDir, featureDir, sibling, pusher, files }
}

export function advanceOrigin(fx, label) {
  appendFileSync(join(fx.pusher, 'METER.md'), `${label}\n`)
  git(fx.pusher, 'add', 'METER.md')
  git(fx.pusher, 'commit', '--quiet', '-m', `meter: ${label}`)
  git(fx.pusher, 'push', '--quiet', 'origin', 'HEAD:main')
}
