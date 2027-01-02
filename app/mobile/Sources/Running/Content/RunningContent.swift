struct RunningContent: Decodable, Equatable {
  let computer: String
  let space: String
  let heading: String?
  let rows: [RunningRow]
  let more: String?
  let spaces: [RunningSpace]
  let empty: String?
  let search: String
  let newThread: String
  let text: RunningText
}
