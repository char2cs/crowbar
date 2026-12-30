struct AddFile: Decodable, Equatable, Identifiable {
  let id: String
  let name: String
  let detail: String?
  let state: AddFileState
}
