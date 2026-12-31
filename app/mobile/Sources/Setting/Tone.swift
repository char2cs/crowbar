import SwiftUI

enum Tone: String, Decodable, CaseIterable {
  case neutral, success, warning, error, pending

  @MainActor
  func color(_ look: Look) -> Color {
    switch self {
    case .neutral, .pending: look.quiet
    case .success: .green
    case .warning: .orange
    case .error: look.danger
    }
  }
}
