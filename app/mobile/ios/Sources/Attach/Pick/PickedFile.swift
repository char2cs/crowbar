struct PickedFile: Encodable, Equatable {
  let name: String
  let path: String
  let mime: String
  let bytes: Int
}
