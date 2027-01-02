import SwiftUI

struct BusyStyle: ProgressViewStyle {
  let ink: Color

  @ViewBuilder
  func makeBody(configuration: Configuration) -> some View {
    switch configuration.fractionCompleted {
    case nil: ProgressView(configuration).progressViewStyle(.circular).tint(ink)
    case _?: ProgressView(configuration)
    }
  }
}
