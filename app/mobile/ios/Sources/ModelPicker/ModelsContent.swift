import Foundation

struct ModelsContent: Decodable, Equatable {
  let title: String
  let providers: [ModelProvider]
  let provider: String?
  let model: String?
  let efforts: [Choice]
  let effort: String?
  let permissions: [Choice]
  let permission: String?

  func chosen(in provider: ModelProvider) -> String? {
    provider.id == self.provider ? model : nil
  }

  func providers(matching query: String) -> [ModelProvider] {
    let needle = query.trimmingCharacters(in: .whitespaces)
    guard !needle.isEmpty else { return providers }
    return providers.compactMap { $0.narrowed(to: needle) }
  }
}
