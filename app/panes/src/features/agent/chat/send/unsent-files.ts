import type { DraftFile } from '@/features/agent/composer/draft/persist/draft-file'

const namesOf = (files: DraftFile[]) => files.map(({ name }) => name).join(', ')

export function unsentFilesNote(files: DraftFile[] = []): string | undefined {
  if (files.length === 0) return undefined
  return `Not sent yet: ${namesOf(files)}. Added to your message once the computer can be reached.`
}

export function unsentFilesRefusal(files: DraftFile[] = []): string | undefined {
  if (files.length === 0) return undefined
  return `Your message waits for ${namesOf(files)}. Send it again when that is in your message.`
}
