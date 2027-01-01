struct CapsuleRequest: Decodable, Equatable {
  let link: CapsuleLink
  let frame: Frame
  let clip: Frame
  let word: String
  let name: String
  let label: String
}
