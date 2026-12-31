import { act } from '@testing-library/react'
import { useShellSheets } from '@/lib/shell/sheet/shell-sheets'
import type { ShellPart } from '@/sdk/around/shell-part'
import type { WishAnswer } from '@/sdk/wish/answer/wish-answer'
import type { OpenWish } from '@/sdk/wish/open-wish'
import type { Wish } from '@/sdk/wish/wish'

interface AskedWish {
  wish: Wish
  isOpen: boolean
  onAnswer(answer: WishAnswer): void
}

export class SheetShell {
  readonly asked: AskedWish[] = []

  get last(): AskedWish {
    const last = this.asked.at(-1)
    if (!last) throw new Error('the page asked for no sheet')
    return last
  }

  wishOf<Kind extends Wish['kind']>(kind: Kind): Extract<Wish, { kind: Kind }> {
    const { wish } = this.last
    if (wish.kind !== kind) throw new Error(`the page asked for ${wish.kind}, not ${kind}`)
    return wish as Extract<Wish, { kind: Kind }>
  }

  async answer(answer: WishAnswer): Promise<void> {
    await act(async () => this.last.onAnswer(answer))
  }

  show(wish: Wish, onAnswer: (answer: WishAnswer) => void): OpenWish {
    const asked: AskedWish = { wish, isOpen: true, onAnswer }
    this.asked.push(asked)
    return {
      change: (changed) => void (asked.wish = changed),
      close: () => void (asked.isOpen = false),
    }
  }
}

export function enterSheetShell(...parts: ShellPart[]): SheetShell {
  const shell = new SheetShell()
  useShellSheets.setState({ parts, ask: (wish, onAnswer) => shell.show(wish, onAnswer) })
  return shell
}

export function leaveSheetShell(): void {
  useShellSheets.setState({ parts: [], ask: null })
}
