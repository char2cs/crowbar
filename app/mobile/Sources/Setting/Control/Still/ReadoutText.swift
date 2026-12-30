import SwiftUI

struct ReadoutText: View {
  let text: String
  @Environment(Look.self) private var look

  var body: some View {
    Text(text).crowbarUI(.subheadline).foregroundStyle(look.quiet)
  }
}
