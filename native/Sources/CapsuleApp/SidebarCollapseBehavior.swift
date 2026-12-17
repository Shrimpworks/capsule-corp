import SwiftUI

/// Keep sidebar transitions inside the existing window frame.
struct SidebarCollapseBehavior: NSViewRepresentable {
    func makeNSView(context: Context) -> Anchor { Anchor() }
    func updateNSView(_ view: Anchor, context: Context) {}

    final class Anchor: NSView {
        override func viewDidMoveToWindow() {
            super.viewDidMoveToWindow()
            configureSidebar()
        }

        override func layout() {
            super.layout()
            // SwiftUI can finish assembling the responder chain after attachment.
            configureSidebar()
        }

        private func configureSidebar() {
            guard window != nil else { return }
            var responder = nextResponder
            while let current = responder {
                if let split = current as? NSSplitViewController,
                   let item = split.splitViewItems.first(where: { $0.behavior == .sidebar }) {
                    if item.collapseBehavior != .useConstraints {
                        item.collapseBehavior = .useConstraints
                    }
                    return
                }
                responder = current.nextResponder
            }
        }
    }
}
