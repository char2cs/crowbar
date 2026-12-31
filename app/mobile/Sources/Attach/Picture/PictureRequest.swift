struct PictureRequest: Decodable {
  let id: String
  let types: Set<String>
  let maxBytes: Int
}
