import Observation
import SwiftUI
import UIKit

@MainActor
@Observable
final class SymbolShelf {
  @ObservationIgnored private var drawings: [String: SymbolDrawing] = [:]
  private let bundle: Bundle

  init(_ bundle: Bundle) {
    self.bundle = bundle
  }

  func drawing(_ name: String) -> SymbolDrawing? {
    if let kept = drawings[name] { return kept }
    let drawing = SymbolFile(name: name).drawing(in: bundle)
    drawings[name] = drawing
    return drawing
  }

  func image(
    _ symbol: Symbol,
    side: CGFloat
  ) -> UIImage? {
    switch symbol {
    case .picture(let data):
      return UIImage(data: data)?.withRenderingMode(.alwaysTemplate)
    case .named(let name):
      return drawing(name).map { image($0, side: side) }
    }
  }

  private func image(
    _ drawing: SymbolDrawing,
    side: CGFloat
  ) -> UIImage {
    let size = CGSize(width: side, height: side)
    return UIGraphicsImageRenderer(size: size)
      .image { context in
        let scale = side / drawing.side
        context.cgContext.scaleBy(x: scale, y: scale)
        for stroke in drawing.strokes { paint(stroke, in: context.cgContext) }
      }
      .withRenderingMode(.alwaysTemplate)
  }

  private func paint(
    _ stroke: SymbolStroke,
    in context: CGContext
  ) {
    context.setAlpha(stroke.opacity)
    context.addPath(stroke.path.cgPath)
    guard let width = stroke.width else { return context.fillPath() }
    context.setLineWidth(width)
    context.setLineCap(.round)
    context.setLineJoin(.round)
    context.strokePath()
  }
}
