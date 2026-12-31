import SwiftUI

struct WrittenField: View {
  let label: String
  let placeholder: String?
  let place: WrittenPlace
  @Environment(Look.self) private var look
  @Environment(Pen.self) private var pen
  @State private var draft = Draft()
  @FocusState private var writing: Bool

  var body: some View {
    TextField(label, text: $draft.text, prompt: placeholder.map(Text.init))
      .crowbarUI()
      .textInputAutocapitalization(.never)
      .autocorrectionDisabled()
      .submitLabel(.done)
      .focused($writing)
      .padding(.horizontal, Spacing.medium)
      .frame(minHeight: Metric.tapTarget)
      .background(look.surface, in: .capsule)
      .accessibilityLabel(label)
      .onChange(of: place, initial: true) { draft.follow(place) }
      .onChange(of: writing) { hold() }
      .onDisappear { pen.leave(draft) }
  }

  private var hold: () -> Void {
    { writing ? pen.take(draft) : pen.leave(draft) }
  }
}
