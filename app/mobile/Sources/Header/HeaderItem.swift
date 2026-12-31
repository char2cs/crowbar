struct HeaderItem: Decodable, Equatable {
  let spot: String
  let frame: Frame
  let id: String
  let label: String
  let marks: [HeaderMark]
  let states: [ElementState]
}
