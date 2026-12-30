enum Command: Decodable, Equatable {
  case app(AppCommand)
  case touch(TouchCommand)
  case keys(KeyCommand)
  case look(LookCommand)
}
