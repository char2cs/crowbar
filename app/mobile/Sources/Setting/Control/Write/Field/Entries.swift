import Observation

@MainActor
@Observable
final class Entries {
  private(set) var list: [Entry] = []
  let blank = Draft()
  @ObservationIgnored private var texts: [String] = []
  @ObservationIgnored private var removed: Int?
  @ObservationIgnored private var made = 0

  func follow(_ setting: TextsSetting) {
    keep(setting)
    texts = setting.texts
    removed = nil
    for place in list.indices {
      list[place].place = .texts(setting, place: place)
      list[place].draft.follow(list[place].place)
    }
    blank.follow(.texts(setting, place: setting.texts.count))
  }

  func remove(
    _ entry: Entry,
    from pen: Pen
  ) {
    removed = list.firstIndex { $0.id == entry.id }
    pen.strike(entry.draft, saying: entry.place.write(""))
  }

  private func keep(_ setting: TextsSetting) {
    let new = setting.texts
    guard new.count != texts.count else { return }
    if let removed, without(removed) == new {
      list.remove(at: removed)
      return
    }
    for change in new.difference(from: texts) { apply(change, of: setting) }
  }

  private func without(_ place: Int) -> [String] {
    var texts = texts
    texts.remove(at: place)
    return texts
  }

  private func apply(
    _ change: CollectionDifference<String>.Change,
    of setting: TextsSetting
  ) {
    switch change {
    case .remove(let place, _, _): list.remove(at: place)
    case .insert(let place, _, _): list.insert(entry(.texts(setting, place: place)), at: place)
    }
  }

  private func entry(_ place: WrittenPlace) -> Entry {
    made += 1
    return Entry(id: made, draft: Draft(), place: place)
  }
}
