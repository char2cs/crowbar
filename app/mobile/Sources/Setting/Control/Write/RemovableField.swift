import SwiftUI

struct RemovableField: View {
  let field: WrittenField
  let remove: (String) -> Void

  var body: some View {
    HStack(spacing: Spacing.small) {
      field
      SymbolButton(symbol: .named("X"), side: SymbolSize.small) { remove("") }
        .accessibilityLabel("Remove \(field.text)")
    }
  }
}
