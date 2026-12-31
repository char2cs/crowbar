struct Screen: Encodable, Equatable {
  private static let text = "text"

  let area: Area
  let parts: [SeenPart]

  func part(_ target: Target) throws -> SeenPart {
    let seen = parts.filter { area.shows($0.area) && target.fits($0) }
    let place = target.place ?? 0
    guard seen.indices.contains(place) else {
      throw Problem(what: "\(target.name) is not on the screen")
    }
    return seen[place]
  }

  func reads(_ text: String) -> Bool {
    let shown = parts.filter { $0.role == Self.text && area.shows($0.area) }
    return Self.letters(shown.map(\.label).joined()).contains(Self.letters(text))
  }

  private static func letters(_ text: String) -> String {
    text.filter { !$0.isWhitespace }
  }

  func fulfils(
    _ wish: Wish,
    of target: Target
  ) -> Bool {
    let isThere = (try? part(target)) != nil
    switch wish {
    case .there: return isThere
    case .gone: return !isThere
    }
  }
}
