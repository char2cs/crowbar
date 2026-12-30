import SwiftUI

struct SchemeFace: View {
  let scheme: Scheme

  var body: some View {
    ZStack {
      if scheme != .dark { SchemeSide(ground: Metric.lightGround, ink: .black) }
      if scheme != .light { dark.clipShape(shape) }
    }
    .accessibilityHidden(true)
  }

  private var dark: SchemeSide { SchemeSide(ground: Metric.darkGround, ink: .white) }

  private var shape: AnyShape {
    scheme == .auto ? AnyShape(HalfShape()) : AnyShape(Rectangle())
  }
}
