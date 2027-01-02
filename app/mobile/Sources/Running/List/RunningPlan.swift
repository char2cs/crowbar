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

  static let usualRow: CGFloat = 52
  static let usualHeading: CGFloat = 34
  private static let between: CGFloat = 8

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
    let spaces = content?.spaces ?? []
    let isQuiet = content?.rows.isEmpty == true && content?.more != nil
    var lines = isQuiet ? [overflow(under: 0, raised)] : []
    var top = spaces.isEmpty ? 0 : heading * (CardFade.slid(raised) - 1)
    for (index, space) in spaces.enumerated() {
      top += index == 0 ? 0 : Self.between
      let item = Item.heading(space.id)
      lines.append(Line(item: item, top: top, height: heading, opacity: CardFade.shown(raised)))
      top += heading
      lines += group(space.rows, under: top, raised)
      top += space.rows.reduce(0) { $0 + (tall[$1.id] ?? row) }
    }
    return lines
  }

  private func group(
    _ rows: [RunningRow],
    under first: CGFloat,
    _ raised: CGFloat
  ) -> [Line] {
    var top = first
    return rows.flatMap { held in
      defer { top += tall[held.id] ?? row }
      return listed(held, under: top, raised)
    }
  }

  private func listed(
    _ held: RunningRow,
    under top: CGFloat,
    _ raised: CGFloat
  ) -> [Line] {
    let isShown = content?.rows.contains { $0.id == held.id } ?? false
    let height = tall[held.id] ?? row
    let opacity = isShown ? 1 : CardFade.late(raised)
    let own = Line(item: .row(held.id), top: top, height: height, opacity: opacity)
    guard held.id == content?.rows.last?.id, content?.more != nil else { return [own] }
    return [own, overflow(under: top + height, raised)]
  }

  private func overflow(
    under top: CGFloat,
    _ raised: CGFloat
  ) -> Line {
    Line(item: .more, top: top, height: row, opacity: CardFade.early(raised))
  }
}
