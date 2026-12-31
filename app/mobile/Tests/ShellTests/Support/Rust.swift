import Foundation

@testable import Crowbar

@MainActor
final class Rust {
  private(set) var told: [Message] = []
  private let answer: (Message) -> Data

  init(answering answer: Data = Data()) {
    self.answer = { _ in answer }
  }

  init(each answer: @escaping (Message) -> Data) {
    self.answer = answer
  }

  func say(_ message: Message) {
    told.append(message)
  }

  func ask(_ message: Message) -> Data {
    told.append(message)
    return answer(message)
  }
}
