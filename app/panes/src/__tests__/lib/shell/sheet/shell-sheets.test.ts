import { afterEach, describe, expect, it } from 'vitest'
import { askShell, shellDraws, useShellDraws } from '@/lib/shell/sheet/shell-sheets'
import { renderHook } from '@testing-library/react'
import { enterSheetShell, leaveSheetShell } from '@/__tests__/__fixtures__/shell/sheet-shell'
import type { ShellPart } from '@/sdk/around/shell-part'
import type { Wish } from '@/sdk/wish/wish'

const MENU: Wish = {
  kind: 'menu',
  anchor: { x: 1, y: 2, width: 3, height: 4 },
  groups: [],
}

afterEach(leaveSheetShell)

describe('what the shell draws itself', () => {
  it.each<{ name: string; parts: ShellPart[]; asked: ShellPart; drawn: boolean }>([
    { name: 'nothing on a desktop', parts: [], asked: 'menu', drawn: false },
    { name: 'a part it named', parts: ['models', 'menu'], asked: 'menu', drawn: true },
    { name: 'not a part it left out', parts: ['models'], asked: 'menu', drawn: false },
  ])('is $name', ({ parts, asked, drawn }) => {
    enterSheetShell(...parts)

    expect(shellDraws(asked)).toBe(drawn)
    expect(renderHook(() => useShellDraws(asked)).result.current).toBe(drawn)
  })
})

describe('askShell', () => {
  it('gives back what the person answered', async () => {
    const shell = enterSheetShell('menu')
    const answer = askShell(MENU)

    await shell.answer({ kind: 'pickEntry', entry: 'copy' })

    expect(shell.last.wish).toEqual(MENU)
    await expect(answer).resolves.toEqual({ kind: 'pickEntry', entry: 'copy' })
  })

  it('refuses where no shell can draw it', async () => {
    await expect(askShell(MENU)).rejects.toThrow('no shell draws menu')
  })
})
