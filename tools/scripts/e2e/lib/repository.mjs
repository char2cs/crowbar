import { execFileSync } from 'node:child_process'
import { join } from 'node:path'
import { STUB_PROVIDER_ID } from './stub-provider.mjs'

export function git(cwd, ...args) {
  const env = { ...process.env, GIT_CEILING_DIRECTORIES: join(cwd, '..') }
  for (const key of Object.keys(env))
    if (key.startsWith('GIT_') && key !== 'GIT_CEILING_DIRECTORIES') delete env[key]
  return execFileSync('git', args, { cwd, env, encoding: 'utf8', maxBuffer: 64 * 1024 * 1024 })
}

export function addRepository(daemon, spaceId, { path, name }) {
  return daemon.post('/v1/ext/git/action', {
    id: 'git.add-repo',
    origin: 'user',
    spaceId,
    values: { path, name },
  })
}

export function addBranchThread(daemon, { spaceId, folderId }, { branch, prompt }) {
  return daemon.post(`/v1/spaces/${spaceId}/threads`, {
    id: crypto.randomUUID(),
    folder: folderId,
    provider: STUB_PROVIDER_ID,
    prompt,
    footers: [
      { ext: 'git', submit: 'git.new-thread', values: { where: 'new-branch', name: branch } },
    ],
  })
}

export async function folderOf(daemon, spaceId, matches) {
  const tree = await daemon.get(`/v1/spaces/${spaceId}/tree`)
  return tree.folders.find(matches) ?? null
}
