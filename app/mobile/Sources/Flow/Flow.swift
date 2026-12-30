import Foundation

@MainActor
struct Flow {
  let next: () throws -> Data?
  let send: (Data) throws -> Void
  let hand: any Hand

  func run() throws {
    while let line = try next() {
      try send(JSONEncoder().encode(answer(to: line)))
    }
  }

  private func answer(to line: Data) -> Answer {
    do {
      return hand.follow(try JSONDecoder().decode(Order.self, from: line))
    } catch {
      return Answer(problem: "The driver can't read this order: \(error)")
    }
  }
}
