enum Message: Encodable, Equatable {
  case findSwipe(FingerTouch)
  case slide(Slide)
  case keyboard(KeyboardMove)

  private enum Key: String, CodingKey {
    case kind
  }

  func encode(to encoder: any Encoder) throws {
    var fields = encoder.container(keyedBy: Key.self)
    switch self {
    case .findSwipe(let touch):
      try fields.encode("findSwipe", forKey: .kind)
      try touch.encode(to: encoder)
    case .slide(let slide):
      try fields.encode("slide", forKey: .kind)
      try slide.encode(to: encoder)
    case .keyboard(let move):
      try fields.encode("keyboard", forKey: .kind)
      try move.encode(to: encoder)
    }
  }
}
