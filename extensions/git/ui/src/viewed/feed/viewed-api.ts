import { inPieces } from '@/listing/in-pieces'
import { callGit, GIT_ACTION } from '@/review/gitcall/git-call'
import type { ViewedChange } from '@/viewed/viewed-change'
import type { StoredMarks } from './stored-marks'

interface ViewedPage {
  workspace: string
  marks: Record<string, string>
  next: string | null
}

export async function readMarks(wsId: string, from?: string): Promise<StoredMarks> {
  const position = from === undefined ? {} : { from }
  const page = await callGit<ViewedPage>(GIT_ACTION.viewed, { workspace: wsId, ...position })
  const marks = new Map(Object.entries(page.marks))
  if (page.next === null) return { owner: page.workspace, marks }
  const rest = await readMarks(wsId, page.next)
  return { owner: page.workspace, marks: new Map([...marks, ...rest.marks]) }
}

export async function sendChange(wsId: string, { marks, viewed }: ViewedChange): Promise<void> {
  for (const piece of inPieces(marks)) {
    const edit = viewed ? { mark: piece } : { clear: piece.map((mark) => mark.path) }
    await callGit<unknown>(GIT_ACTION.viewed, { workspace: wsId, ...edit })
  }
}
