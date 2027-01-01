import SwiftUI

struct RemovableField: View {
  let field: WrittenField
  let text: String
  let remove: () -> Void

  var body: some View {
    HStack(spacing: Spacing.small) {
      field
      SymbolButton(symbol: .own(.cross), side: SymbolSize.small, press: remove)
        .accessibilityLabel("Remove \(text)")
    }
  }
}
