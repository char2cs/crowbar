import Foundation

struct RowReply: Decodable {
  let row: HeldRow?

  @MainActor
  static func row(
    at point: CGPoint,
    from answers: Answers
  ) -> HeldRow? {
    answers.read(Self.self, to: .findRow(place: Spot(point)))?.row
  }
}
