@testable import Crowbar

extension RunningContent {
  static let idle = RunningContent(
    computer: "studio",
    space: "home",
    heading: nil,
    rows: [],
    more: nil,
    spaces: [],
    empty: "Nothing is running.",
    search: "Search working threads",
    newThread: "New thread",
    text: .usual
  )
}

extension RunningText {
  private static let times: Double = 3
  private static let spins: Double = 1.5

  static let huge = RunningText(
    scale: times,
    huge: true,
    name: usual.name * times,
    monoName: usual.monoName * times,
    nameLine: usual.nameLine * times,
    detail: usual.detail * times,
    monoDetail: usual.monoDetail * times,
    detailLine: usual.detailLine * times,
    spinner: usual.spinner * spins,
    gap: usual.gap,
    partsGap: usual.partsGap * times
  )
}

extension RunningContent {
  func lettered(_ text: RunningText) -> RunningContent {
    RunningContent(
      computer: computer,
      space: space,
      heading: heading,
      rows: rows,
      more: more,
      spaces: spaces,
      empty: empty,
      search: search,
      newThread: newThread,
      text: text
    )
  }
}

extension RunningContent {
  func without(_ row: String) -> RunningContent {
    RunningContent(
      computer: computer,
      space: space,
      heading: heading,
      rows: rows.filter { $0.id != row },
      more: more,
      spaces: spaces.map { held in
        RunningSpace(
          id: held.id,
          name: held.name,
          tile: held.tile,
          rows: held.rows.filter { $0.id != row }
        )
      },
      empty: empty,
      search: search,
      newThread: newThread,
      text: text
    )
  }
}
