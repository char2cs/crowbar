import SwiftUI

struct OpenMark: View {
  private static let caret = Symbol.named("CaretRight")

  let setting: OpenSetting
  @Environment(Look.self) private var look

  var body: some View {
    HStack(spacing: Spacing.small) {
      if let text = setting.text { ReadoutText(text: text).lineLimit(1) }
      SymbolView(Self.caret, side: SymbolSize.small)
        .foregroundStyle(look.quiet)
        .flipsForRightToLeftLayoutDirection(true)
    }
  }
}
