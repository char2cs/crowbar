import Foundation

@testable import Crowbar

@MainActor
final class Rust {
  private(set) var told: [Message] = []
  private let answer: Data

  init(answering answer: Data = Data()) {
    self.answer = answer
  }

  func say(_ message: Message) {
    told.append(message)
  }

  func ask(_ message: Message) -> Data {
    told.append(message)
    return answer
  }
}
