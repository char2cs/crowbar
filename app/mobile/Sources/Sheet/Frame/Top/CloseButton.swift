import SwiftUI

struct CloseButton: View {
  let close: () -> Void

  var body: some View {
    Button(action: close) { SymbolView(.own(.cross)) }
      .accessibilityLabel("Close")
      .accessibilityIdentifier("close")
  }
}
