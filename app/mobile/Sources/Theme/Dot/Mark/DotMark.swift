import SwiftUI

struct DotMark: View {
  nonisolated private static let firstRadius: CGFloat = 22
  private static let first = firstRadius + firstRadius
  private static let other: CGFloat = 30
  private static let firstRing: CGFloat = 6
  private static let otherRing: CGFloat = 3
  nonisolated private static let shadow: CGFloat = 4
  nonisolated static let reach = firstRadius + shadow

  let dot: ThemeDot
  let place: Int
  let say: Message.Say

  private var side: CGFloat { place == 0 ? Self.first : Self.other }

  var body: some View {
    Circle()
      .fill(dot.color.color)
      .strokeBorder(.white, lineWidth: place == 0 ? Self.firstRing : Self.otherRing)
      .frame(width: side, height: side)
      .shadow(radius: Self.shadow)
      .accessibilityElement()
      .accessibilityLabel("Colour \(place + 1)")
      .accessibilityIdentifier("dot-\(place)")
      .accessibilityActions { steps }
  }

  private var steps: some View {
    ForEach(DotStep.allCases) { step in
      Button(step.rawValue, action: take(step))
    }
  }

  private var take: (DotStep) -> () -> Void {
    { step in
      { say(.moveDot(dot: place, place: step.place(from: dot.place), phase: .ended)) }
    }
  }
}
