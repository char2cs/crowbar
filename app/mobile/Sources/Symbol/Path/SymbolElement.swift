import SwiftUI

struct SymbolElement {
  let text: Substring

  var side: Double? { value("viewBox")?.split(separator: " ").last.flatMap { Double($0) } }
  private var opacity: Double { number("opacity") ?? 1 }

  private var outline: Path? {
    if text.hasPrefix("path ") { return value("d").map(PathReader.path) }
    guard text.hasPrefix("rect ") else { return nil }
    let frame = CGRect(
      x: number("x") ?? 0,
      y: number("y") ?? 0,
      width: number("width") ?? 0,
      height: number("height") ?? 0
    )
    return Path(roundedRect: frame, cornerRadius: number("rx") ?? 0)
  }

  func stroke(width: Double?) -> SymbolStroke? {
    outline.map { SymbolStroke(path: $0, width: width, opacity: opacity) }
  }

  func number(_ name: String) -> Double? { value(name).flatMap(Double.init) }

  private func value(_ name: String) -> String? {
    guard let start = text.range(of: " \(name)=\"") else { return nil }
    return String(text[start.upperBound...].prefix { $0 != "\"" })
  }
}
