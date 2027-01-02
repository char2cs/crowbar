import Observation
import SwiftUI
import UIKit

@MainActor
@Observable
final class Look {
  private static let soft = 0.07

  private var palette: Palette?

  var surface: Color { palette?.surface.color ?? Color(uiColor: .systemGroupedBackground) }
  var raised: Color {
    palette?.raised.color ?? Color(uiColor: .secondarySystemGroupedBackground)
  }
  var text: Color { palette?.text.color ?? .primary }
  var soft: Color { text.opacity(Self.soft) }
  var quiet: Color { palette?.quiet.color ?? .secondary }
  var accent: Color { palette?.accent.color ?? .accentColor }
  var onAccent: Color { palette?.onAccent.color ?? .white }
  var danger: Color { palette?.danger.color ?? .red }

  func words(on button: ActionButton) -> Color {
    switch button.role {
    case .main: button.enabled ? onAccent : quiet
    case .dangerous: danger
    case .plain, .cancel: text
    }
  }

  func follow(
    _ request: LookRequest,
    on window: UIWindow
  ) {
    palette = request.colors
    window.overrideUserInterfaceStyle = request.scheme.style
    window.tintColor = request.colors.accent.ink
  }
}
