import SwiftUI

struct WrittenField: View {
  let label: String
  let text: String
  let placeholder: String?
  let write: (String) -> Void
  @Environment(Look.self) private var look
  @State private var draft = ""
  @FocusState private var writing: Bool

  var body: some View {
    TextField(label, text: $draft, prompt: placeholder.map(Text.init))
      .crowbarUI()
      .textInputAutocapitalization(.never)
      .autocorrectionDisabled()
      .submitLabel(.done)
      .focused($writing)
      .padding(.horizontal, Spacing.medium)
      .frame(minHeight: Metric.tapTarget)
      .background(look.surface, in: .capsule)
      .accessibilityLabel(label)
      .onAppear { draft = text }
      .onChange(of: text) { draft = text }
      .onChange(of: writing) { if !writing, draft != text { write(draft) } }
      .onDisappear { if writing, draft != text { write(draft) } }
  }
}
