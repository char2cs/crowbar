enum TouchCommand: Decodable, Equatable {
  case tap(target: Target)
  case tapTwice(target: Target)
  case hold(target: Target, seconds: Double)
  case move(fingers: [Finger])
}
