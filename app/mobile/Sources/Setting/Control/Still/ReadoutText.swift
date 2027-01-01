import SwiftUI

struct ReadoutText: View {
  let text: String
  @Environment(Look.self) private var look

  var body: some View {
    WholeText(text: text).crowbarUI(.subheadline).foregroundStyle(look.quiet)
  }
}
