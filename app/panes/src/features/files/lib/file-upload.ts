import { workspaceRef, writeDocument } from '@/lib/api/documents'
import { joinPath } from '@/utils/path-helpers'
import { createFileNode } from './file-tree-api'

function pickFiles(): Promise<File[]> {
  return new Promise((resolve) => {
    const input = document.createElement('input')
    input.type = 'file'
    input.multiple = true
    input.onchange = () => resolve(input.files ? Array.from(input.files) : [])
    input.oncancel = () => resolve([])
    input.click()
  })
}

function base64Payload(dataUrl: string): string {
  const comma = dataUrl.indexOf(',')
  return comma === -1 ? '' : dataUrl.slice(comma + 1)
}

function readFileAsBase64(file: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () =>
      typeof reader.result === 'string'
        ? resolve(base64Payload(reader.result))
        : reject(new Error('file-upload: unexpected FileReader result'))
    reader.onerror = () => reject(reader.error ?? new Error('file-upload: read failed'))
    reader.readAsDataURL(file)
  })
}

async function uploadFile(wsId: string, directoryPath: string, file: File): Promise<string> {
  const content = await readFileAsBase64(file)
  const dest = directoryPath ? joinPath(directoryPath, file.name) : file.name
  await createFileNode(wsId, dest, 'file')
  await writeDocument(workspaceRef(wsId, dest), content, { encoding: 'base64' })
  return dest
}

export async function pickAndUploadFiles(wsId: string, directoryPath: string): Promise<string[]> {
  const files = await pickFiles()
  return files.reduce<Promise<string[]>>(
    async (written, file) => [...(await written), await uploadFile(wsId, directoryPath, file)],
    Promise.resolve([]),
  )
}
