struct AddContent: Decodable, Equatable {
  let title: String
  let note: String?
  let sources: [AddSource]
  let files: [AddFile]
  let hint: String?
  let attach: ActionButton
}
