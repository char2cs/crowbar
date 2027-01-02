@testable import Crowbar

extension RunningContent {
  static let idle = RunningContent(
    computer: "studio",
    space: "home",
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
  static let huge = RunningText(
    scale: 3,
    huge: true,
    name: 51,
    monoName: 46.5,
    nameLine: 66,
    detail: 40.5,
    monoDetail: 36,
    detailLine: 54,
    spinner: 25.5,
    gap: 12,
    partsGap: 15
  )
}

extension RunningContent {
  func lettered(_ text: RunningText) -> RunningContent {
    RunningContent(
      computer: computer,
      space: space,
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
