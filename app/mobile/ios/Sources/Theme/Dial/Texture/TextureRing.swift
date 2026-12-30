import SwiftUI

struct TextureRing: View {
  private static let side: CGFloat = 70
  private static let ring: CGFloat = 33
  private static let face: CGFloat = 42
  private static let tick: CGFloat = 4
  private static let dimmed = 0.3
  private static let handWidth: CGFloat = 6
  private static let handHeight: CGFloat = 13
  private static let handPlace: CGFloat = 14.5

  let hand: TextureHand
  @Environment(Look.self) private var look

  var body: some View {
    ZStack {
      ticks
      Circle().fill(look.raised).frame(width: Self.face, height: Self.face)
      Capsule()
        .frame(width: Self.handWidth, height: Self.handHeight)
        .offset(y: -Self.handPlace)
        .rotationEffect(.degrees(hand.degrees))
    }
    .foregroundStyle(look.text)
    .frame(width: Self.side, height: Self.side)
  }

  private var ticks: some View {
    ForEach(0..<TextureHand.ticks, id: \.self) { tick in
      Circle()
        .frame(width: Self.tick, height: Self.tick)
        .opacity(hand.isLit(tick) ? 1 : Self.dimmed)
        .offset(y: -Self.ring)
        .rotationEffect(.degrees(TextureHand.degrees(of: tick)))
    }
  }
}
