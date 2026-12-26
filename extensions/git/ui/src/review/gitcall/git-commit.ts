export interface GitCommit {
  hash: string
  shortHash: string
  message: string
  description?: string
  author: string
  email?: string
  date: string
}
