import SwiftUI

struct SymbolView: View {
  private let symbol: Symbol
  @Environment(SymbolShelf.self) private var shelf
  @ScaledMetric private var side: CGFloat

  init(
    _ symbol: Symbol,
    side: CGFloat = SymbolSize.standard
  ) {
    self.symbol = symbol
    _side = ScaledMetric(wrappedValue: side, relativeTo: .body)
  }

  var body: some View {
    shelf.image(symbol, side: side)
      .map { Image(uiImage: $0).resizable().scaledToFit() }
      .frame(width: side, height: side)
      .accessibilityHidden(true)
  }
}
