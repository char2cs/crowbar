enum LookCommand: Decodable, Equatable {
  case list
  case alerts
  case read(target: Target)
  case expect(target: Target, wish: Wish)
  case expectText(text: String)
  case picture
}
