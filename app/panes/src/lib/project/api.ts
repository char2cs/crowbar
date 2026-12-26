import { apiFetch } from '@/lib/api/fetch'
import { projectBase } from '@/lib/project/project-url'

export async function renameProject(projectId: string, name: string): Promise<void> {
  return apiFetch(projectBase(projectId), {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name }),
  })
}
