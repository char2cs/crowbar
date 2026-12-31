enum AppCommand: Decodable, Equatable {
  case launch(arguments: [String])
  case terminate
  case leave
  case comeBack
  case turn(way: Way)
  case answerAlert(button: String)
}
