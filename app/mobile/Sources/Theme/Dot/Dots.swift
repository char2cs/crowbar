import SwiftUI

struct Dots: View {
  private static let travel = 0.35

  let dots: [ThemeDot]
  let grid: DotGrid
  let held: Int?
  let say: Message.Say
  @Environment(\.accessibilityReduceMotion) private var stands

  private var motion: Animation? {
    held != nil || stands ? nil : .snappy(duration: Self.travel)
  }

  var body: some View {
    ZStack {
      DotGround()
      marks
    }
  }

  private var marks: some View {
    ForEach(Array(dots.enumerated()), id: \.offset) { place, dot in
      DotMark(dot: dot, place: place, say: say)
        .position(grid.point(dot.place))
        .animation(motion, value: dot)
    }
  }
}
