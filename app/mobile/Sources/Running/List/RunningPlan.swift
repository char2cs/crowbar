import CoreGraphics

struct RunningPlan: Equatable {
  enum Item: Hashable {
    case heading(String)
    case row(String)
    case more
  }

  struct Line: Equatable {
    let item: Item
    let top: CGFloat
    let height: CGFloat
    let opacity: CGFloat
  }

  private struct Part {
    let item: Item
    let height: CGFloat
    let opacity: CGFloat
    var gap: CGFloat = 0
  }

  static let usualRow: CGFloat = 52
  static let usualHeading: CGFloat = 34
  private static let between: CGFloat = 8
  private static let fadesBy: CGFloat = 2

  let content: RunningContent?
  let row: CGFloat
  let heading: CGFloat
  var tall: [String: CGFloat] = [:]

  var closedHeight: CGFloat {
    let rows = content?.rows.map { tall[$0.id] ?? row } ?? []
    return rows.reduce(content?.more == nil ? 0 : row, +)
  }

  func lines(at progress: CGFloat) -> [Line] {
    let raised = min(max(progress, 0), 1)
    var top: CGFloat = 0
    return parts(raised)
      .map { part in
        top += part.gap
        defer { top += part.height }
        return Line(item: part.item, top: top, height: part.height, opacity: part.opacity)
      }
  }

  private func parts(_ raised: CGFloat) -> [Part] {
    let spaces = content?.spaces ?? []
    let isQuiet = content?.rows.isEmpty == true && content?.more != nil
    let quiet = isQuiet ? [overflow(raised)] : []
    return quiet
      + spaces.enumerated()
      .flatMap { index, space in
        let gap = index == 0 ? 0 : Self.between * raised
        let head = Part(
          item: .heading(space.id),
          height: heading * raised,
          opacity: raised,
          gap: gap
        )
        return [head] + space.rows.flatMap { listed($0, raised) }
      }
  }

  private func listed(
    _ held: RunningRow,
    _ raised: CGFloat
  ) -> [Part] {
    let isShown = content?.rows.contains { $0.id == held.id } ?? false
    let height = tall[held.id] ?? row
    let own = Part(
      item: .row(held.id),
      height: isShown ? height : height * raised,
      opacity: isShown ? 1 : raised
    )
    guard held.id == content?.rows.last?.id, content?.more != nil else { return [own] }
    return [own, overflow(raised)]
  }

  private func overflow(_ raised: CGFloat) -> Part {
    let fading = max(0, 1 - raised * Self.fadesBy)
    return Part(item: .more, height: row * (1 - raised), opacity: fading)
  }
}
