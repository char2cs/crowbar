import { act, fireEvent, render, renderHook, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useEnvTemplateFile } from '@/features/file-explorer/hooks/action/use-env-template-file'
import { ApiError } from '@/lib/errors/problem/api-error'

const { readDocument, writeDocument } = vi.hoisted(() => ({
  readDocument: vi.fn(),
  writeDocument: vi.fn<(ref: { path: string }, text: string) => Promise<void>>(async () => {}),
}))
vi.mock('@/lib/api/document/documents', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/api/document/documents')>()),
  readDocument,
  writeDocument,
}))

const missing = new ApiError('gone', 404)

function mount(createdPath: string | undefined = undefined) {
  const handlers = {
    onCreateNewFileInDirectory: vi.fn(async () => createdPath),
    onRefreshDirectory: vi.fn(),
    onCreated: vi.fn(),
  }
  const hook = renderHook(() => useEnvTemplateFile({ workspaceId: 'ws-1', ...handlers }))
  return { ...hook, handlers }
}

function sourceOnly(target: string) {
  readDocument.mockImplementation(async (ref: { path: string }) => {
    if (ref.path === target) throw missing
    return { text: 'KEY=secret\n' }
  })
}

beforeEach(() => vi.clearAllMocks())

describe('useEnvTemplateFile', () => {
  it.each([
    {
      name: 'creates the template next to the source with values stripped',
      source: 'app/.env',
      created: [['app', '.env.example']],
      written: ['app/.env.example'],
    },
    {
      name: 'does nothing when the target is the source itself',
      source: 'app/.env.example',
      created: [],
      written: [],
    },
  ])('$name', async ({ source, created, written }) => {
    sourceOnly('app/.env.example')
    const { result, handlers } = mount()

    await act(() => result.current.createEnvTemplateFile(source, '.env.example'))

    expect(handlers.onCreateNewFileInDirectory.mock.calls).toEqual(created)
    expect(writeDocument.mock.calls.map(([ref]) => ref.path)).toEqual(written)
    expect(writeDocument.mock.calls.every(([, text]) => !String(text).includes('secret'))).toBe(
      true,
    )
    expect(handlers.onCreated.mock.calls).toEqual(written.map((path) => [path]))
  })

  it('asks before overwriting an existing file and only overwrites once confirmed', async () => {
    readDocument.mockResolvedValue({ text: 'KEY=secret\n' })
    const { result, handlers } = mount()
    const view = render(<>{result.current.envOverwriteDialog}</>)
    expect(view.container.textContent).toBe('')

    await act(() => result.current.createEnvTemplateFile('.env', '.env.example'))
    expect(writeDocument).not.toHaveBeenCalled()
    view.rerender(<>{result.current.envOverwriteDialog}</>)
    expect(screen.getByText('.env.example already exists. Overwrite it?')).toBeTruthy()

    await act(async () => fireEvent.click(screen.getByText('Overwrite')))

    await waitFor(() => expect(handlers.onCreated).toHaveBeenCalled())
    expect(writeDocument).toHaveBeenCalledTimes(1)
    expect(handlers.onCreateNewFileInDirectory).not.toHaveBeenCalled()
  })
})
