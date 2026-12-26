import Foundation

struct SettingsState: Decodable, Equatable {
  let open: Bool
  let theme: String
  let themes: [ThemeChoice]
  let pages: [SettingsPageItem]
  let page: String?

  var listedPages: [SettingsPageItem] { pages.filter { $0.id != "hosts" } }

  var requestedPath: [SettingsRoute] {
    listedPages.filter { $0.id == page }.prefix(1).map { .page(id: $0.id, label: $0.label) }
  }
}
