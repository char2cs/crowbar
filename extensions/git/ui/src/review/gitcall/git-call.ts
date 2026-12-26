import { request } from '@crowbar/pane-sdk'

export const GIT_ACTION = {
  diff: 'git.diff',
  log: 'git.log',
  status: 'git.status',
  identity: 'git.identity',
  viewed: 'git.viewed',
  reviewList: 'git.review-list',
  reviewPost: 'git.review-post',
  reviewReply: 'git.review-reply',
  reviewResolve: 'git.review-resolve',
  reviewDeleteThread: 'git.review-delete-thread',
  reviewDeleteMessage: 'git.review-delete-message',
  reviewEditMessage: 'git.review-edit-message',
  reviewSearch: 'git.review-search',
} as const

export async function callGit<T>(action: string, args: object): Promise<T> {
  return (await request(action, args)) as T
}
