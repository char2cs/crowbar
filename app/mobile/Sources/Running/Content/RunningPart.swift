struct RunningPart: Decodable, Equatable {
  enum Tone: String, Decodable, CaseIterable {
    case neutral, muted, waiting, positive, negative, accent
  }

  enum Face: String, Decodable, CaseIterable {
    case text, provisional, mono, heading
  }

  private enum CodingKeys: String, CodingKey {
    case text, tone
    case face = "font"
  }

  let text: String
  let tone: Tone
  let face: Face
}
