struct RunningPlace: Decodable, Equatable {
  let page: Frame
  let clip: Frame
  let round: [Double]
  let opacity: Double
  let come: Double
  let veil: Tint
}
