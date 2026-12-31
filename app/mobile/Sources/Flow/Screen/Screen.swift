struct Screen: Encodable, Equatable {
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
