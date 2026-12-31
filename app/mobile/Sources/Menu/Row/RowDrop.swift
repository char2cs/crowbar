import UIKit

struct RowDrop: Decodable, Equatable {
  enum Operation: String, Decodable, CaseIterable {
    case move, forbidden, cancel
  }

  let operation: Operation
  let frame: Frame?

  var proposed: UIDropOperation {
    switch operation {
    case .move: .move
    case .forbidden: .forbidden
    case .cancel: .cancel
    }
  }

  @MainActor
  static func answer(
    to question: Message,
    from answers: Answers
  ) -> RowDrop {
    answers.read(Self.self, to: question) ?? RowDrop(operation: .cancel, frame: nil)
  }
}
