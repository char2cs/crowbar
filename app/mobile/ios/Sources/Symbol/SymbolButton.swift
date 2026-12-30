import SwiftUI

struct SymbolButton: View {
  let symbol: Symbol
  var side = SymbolSize.standard
  let press: () -> Void

  var body: some View {
    Button(action: press) {
      SymbolView(symbol, side: side)
        .frame(minWidth: Metric.tapTarget, minHeight: Metric.tapTarget)
        .contentShape(.rect)
    }
    .buttonStyle(.plain)
  }
}
