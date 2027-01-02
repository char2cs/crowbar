import SwiftUI

struct CloseButton: View {
  let close: () -> Void

  var body: some View {
    Button(action: close) {
      SymbolView(.own(.cross))
        .frame(width: Metric.tapTarget, height: Metric.tapTarget)
        .contentShape(.circle)
    }
    .buttonStyle(.plain)
    .glassEffect(.regular.interactive(), in: .circle)
    .accessibilityLabel("Close")
    .accessibilityIdentifier("close")
  }
}
