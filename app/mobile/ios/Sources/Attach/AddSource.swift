struct AddSource: Decodable, Equatable, Identifiable {
  enum Opens: String, Decodable, CaseIterable {
    case camera, photos, files, nothing
  }

  let id: String
  let title: String
  let icon: Symbol?
  let opens: Opens
}
