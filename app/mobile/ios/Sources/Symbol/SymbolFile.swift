import Foundation

struct SymbolFile {
  private static let folder = "icons"
  private static let type = "svg"
  private static let plain = "regular"
  private static let weights = ["fill", "bold", "duotone"]

  let name: String

  var places: [String] {
    let stem = name.reduce(into: "") { stem, letter in
      if letter.isUppercase, !stem.isEmpty { stem.append("-") }
      stem.append(contentsOf: letter.lowercased())
    }
    let weighted = Self.weights.filter { stem.hasSuffix("-\($0)") }
      .map { "\($0)/\(stem.dropLast($0.count + 1))" }
    return weighted + ([Self.plain] + Self.weights).map { "\($0)/\(stem)" }
  }

  func drawing(in bundle: Bundle) -> SymbolDrawing? {
    let found = places.lazy.compactMap {
      bundle.url(forResource: "\(Self.folder)/\($0)", withExtension: Self.type)
    }
    guard let place = found.first, let text = try? String(contentsOf: place, encoding: .utf8)
    else { return nil }
    return SymbolDrawing(text)
  }
}
