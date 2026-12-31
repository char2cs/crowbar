import Foundation
import OSLog

struct Answers {
  typealias Log = @MainActor (String, any Error) -> Void

  let ask: Message.Ask
  let log: Log

  init(
    ask: @escaping Message.Ask,
    log: @escaping Log = Self.write
  ) {
    self.ask = ask
    self.log = log
  }

  @MainActor
  func read<Reply: Decodable>(
    _ reply: Reply.Type,
    to question: Message
  ) -> Reply? {
    do {
      return try JSONDecoder().decode(reply, from: ask(question))
    } catch {
      log(question.name, error)
      return nil
    }
  }

  @MainActor
  private static func write(
    _ question: String,
    _ error: any Error
  ) {
    Logger().error("Rust's answer to \(question, privacy: .public) can't be read: \(error)")
  }
}
