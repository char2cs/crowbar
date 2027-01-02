import SwiftUI

struct OpenMark: View {
  private static let caret = Symbol.own(.caretRight)

  @Environment(Look.self) private var look

  var body: some View {
    SymbolView(Self.caret, side: SymbolSize.small)
      .foregroundStyle(look.quiet)
      .flipsForRightToLeftLayoutDirection(true)
  }
}
