import Foundation

struct ModelProvider: Decodable, Equatable, Identifiable {
  let id: String
  let title: String
  let icon: Symbol?
  let models: [Choice]

  func narrowed(to needle: String) -> Self? {
    guard !title.localizedCaseInsensitiveContains(needle) else { return self }
    let found = models.filter { $0.title.localizedCaseInsensitiveContains(needle) }
    guard !found.isEmpty else { return nil }
    return Self(id: id, title: title, icon: icon, models: found)
  }
}
