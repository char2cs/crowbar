import Foundation

struct SettingsSection: Decodable, Equatable, Identifiable {
  let id: String
  let title: String?
  let detail: String?
  let chooser: SettingsControl?
  let columns: [String]
  let rows: [SettingsRow]
  let movable: Bool
  let loading: Bool

  var hasGrips: Bool { movable && rows.count > 1 }

  func move(
    _ places: IndexSet,
    to gap: Int
  ) -> Message? {
    guard let from = places.first, rows.indices.contains(from) else { return nil }
    let place = gap > from ? gap - 1 : gap
    guard place != from, rows.indices.contains(place) else { return nil }
    return .moveRow(section: id, row: rows[from].id, place: place)
  }

  func step(
    _ row: SettingsRow,
    by steps: Int
  ) -> Message? {
    guard movable, let from = rows.firstIndex(of: row) else { return nil }
    return move([from], to: steps > 0 ? from + steps + 1 : from + steps)
  }
}
