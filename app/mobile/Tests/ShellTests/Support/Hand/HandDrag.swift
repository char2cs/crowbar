import UIKit

@MainActor
final class HandDrag: NSObject, UIDragSession {
  let items: [UIDragItem] = []
  let allowsMoveOperation = true
  let isRestrictedToDraggingApplication = true
  var localContext: Any?

  func location(in view: UIView) -> CGPoint { .zero }

  func hasItemsConforming(toTypeIdentifiers types: [String]) -> Bool { false }

  func canLoadObjects(ofClass type: any NSItemProviderReading.Type) -> Bool { false }
}
