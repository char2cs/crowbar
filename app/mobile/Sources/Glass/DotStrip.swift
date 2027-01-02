import Foundation

struct DotStrip {
  struct Dot {
    let frame: CGRect
    let shares: [Double]
  }

  private static let circle = "circle "
  private static let seconds = "s"

  let side: Double
  let duration: Double
  let dots: [Dot]

  var stillFrame: Int {
    let frames = dots.first?.shares.indices ?? 0..<0
    return frames.max { light($0) < light($1) } ?? 0
  }

  init?(_ text: String) {
    let parts = text.split(separator: "<").map(SymbolElement.init)
    let circles = zip(parts, parts.dropFirst()).filter { $0.0.text.hasPrefix(Self.circle) }
    guard
      let side = parts.first?.side,
      let length = circles.first?.1.value("dur"),
      let duration = Double(length.replacing(Self.seconds, with: ""))
    else { return nil }
    self.side = side
    self.duration = duration
    dots = circles.compactMap(Self.dot)
  }

  init?(
    in bundle: Bundle,
    named name: String = "syncing"
  ) {
    guard
      let place = bundle.url(forResource: name, withExtension: "svg"),
      let text = try? String(contentsOf: place, encoding: .utf8)
    else { return nil }
    self.init(text)
  }

  private static func dot(
    circle: SymbolElement,
    motion: SymbolElement
  ) -> Dot? {
    guard
      let middle = circle.number("cx"),
      let height = circle.number("cy"),
      let radius = circle.number("r"),
      let values = motion.value("values")
    else { return nil }
    let shares = values.split(separator: ";").compactMap { Double($0) }
    let point = CGRect(x: middle, y: height, width: 0, height: 0)
    return Dot(frame: point.insetBy(dx: -radius, dy: -radius), shares: shares)
  }

  private func light(_ frame: Int) -> Double {
    dots.reduce(0) { $0 + $1.shares[frame] }
  }
}
