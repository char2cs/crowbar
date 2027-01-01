import UIKit

struct RowReply: Decodable {
  let row: HeldRow?

  @MainActor
  static func row(
    at point: CGPoint,
    in host: UIView,
    from answers: Answers
  ) -> HeldRow? {
    guard host.hitTest(point, with: nil) === host else { return nil }
    return answers.read(Self.self, to: .findRow(place: Spot(point)))?.row
  }
}
