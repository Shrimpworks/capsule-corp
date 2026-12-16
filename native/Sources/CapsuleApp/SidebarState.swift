import SwiftUI

@MainActor @Observable
final class SidebarState {
    private(set) var isVisible = true

    var columnVisibility: NavigationSplitViewVisibility {
        get { isVisible ? .all : .detailOnly }
        set { isVisible = newValue != .detailOnly }
    }

    var menuTitle: String { isVisible ? "Hide Sidebar" : "Show Sidebar" }

    func toggle() { isVisible.toggle() }

    func toggleFromMenu(reduceMotion: Bool) {
        withAnimation(reduceMotion ? nil : .default) { toggle() }
    }
}

struct SidebarCommands: Commands {
    let sidebar: SidebarState
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    var body: some Commands {
        CommandGroup(replacing: .sidebar) {
            Button(sidebar.menuTitle) {
                sidebar.toggleFromMenu(reduceMotion: reduceMotion)
            }
            .keyboardShortcut("s", modifiers: [.control, .command])
        }
    }
}
