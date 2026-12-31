import SwiftUI

struct CloseButton: View {
  let close: () -> Void

  var body: some View {
    Button(action: close) { SymbolView(.named("X")) }
      .accessibilityLabel("Close")
      .accessibilityIdentifier("close")
  }
}
