import CoreGraphics

struct EffortDial: Equatable {
  let levels: [String]
  let chosen: String?

  var place: Int? { chosen.flatMap(levels.firstIndex(of:)) }

  func level(at place: Int) -> String? {
    guard levels.indices.contains(place), levels[place] != chosen else { return nil }
    return levels[place]
  }

  func level(steps: Int) -> String? { place.flatMap { level(at: $0 + steps) } }

  func place(
    at position: CGFloat,
    of width: CGFloat
  ) -> Int {
    guard !levels.isEmpty, width > 0 else { return 0 }
    return min(levels.count - 1, max(0, Int(position / width * CGFloat(levels.count))))
  }

  func filled(through place: Int?) -> CGFloat {
    guard let place, !levels.isEmpty else { return 0 }
    return CGFloat(place + 1) / CGFloat(levels.count)
  }
}
