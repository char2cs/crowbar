struct Grip<Part> {
  private(set) var part: Part?

  mutating func move(_ touched: Part?) -> Phase? {
    guard part == nil else { return .moved }
    part = touched
    return touched.map { _ in .began }
  }

  mutating func end() -> Part? {
    defer { part = nil }
    return part
  }
}
