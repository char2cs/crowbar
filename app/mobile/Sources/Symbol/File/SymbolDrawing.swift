import SwiftUI

struct SymbolDrawing {
  let side: Double
  let strokes: [SymbolStroke]

  init?(_ text: String) {
    let elements = text.split(separator: "<").map(SymbolElement.init)
    guard let root = elements.first(where: { $0.side != nil }), let side = root.side else {
      return nil
    }
    self.side = side
    let width = root.number("stroke-width")
    strokes = elements.compactMap { $0.stroke(width: width) }
  }
}
