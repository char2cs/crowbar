import Observation
import SwiftUI
import UIKit

@MainActor
@Observable
final class Look {
  private var palette: Palette?

  var surface: Color { palette?.surface.color ?? Color(uiColor: .systemGroupedBackground) }
  var raised: Color {
    palette?.raised.color ?? Color(uiColor: .secondarySystemGroupedBackground)
  }
  var text: Color { palette?.text.color ?? .primary }
  var quiet: Color { palette?.quiet.color ?? .secondary }
  var accent: Color { palette?.accent.color ?? .accentColor }
  var danger: Color { palette?.danger.color ?? .red }

  func follow(
    _ request: LookRequest,
    on window: UIWindow
  ) {
    palette = request.colors
    window.overrideUserInterfaceStyle = request.scheme.style
    window.tintColor = request.colors.accent.ink
  }
}
