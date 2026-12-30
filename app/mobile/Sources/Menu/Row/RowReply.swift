import Foundation

struct RowReply: Decodable {
  let row: HeldRow?

  @MainActor
  static func row(
    at point: CGPoint,
    ask: Message.Ask
  ) -> HeldRow? {
    let answer = ask(.findRow(place: Spot(point)))
    return (try? JSONDecoder().decode(Self.self, from: answer))?.row
  }
}
