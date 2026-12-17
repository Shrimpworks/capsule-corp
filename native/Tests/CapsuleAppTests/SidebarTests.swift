import AppKit
import SwiftUI
import Testing
@testable import CapsuleApp

@MainActor
struct SidebarTests {
    private func descendant<T: NSView>(_ type: T.Type, in view: NSView) -> T? {
        if let match = view as? T { return match }
        for child in view.subviews {
            if let match = descendant(type, in: child) { return match }
        }
        return nil
    }

    @Test func hostedSidebar() async throws {
        _ = NSApplication.shared
        let model = DraftModel()
        let sidebar = SidebarState()
        let host = NSHostingController(rootView: DraftWindow(model: model, sidebar: sidebar)
            .frame(minWidth: 740, minHeight: 520))
        let window = NSWindow(contentViewController: host)
        window.setContentSize(NSSize(width: 940, height: 640))
        defer { model.setVisible(false) }

        func layout(until ready: () -> Bool) async {
            for _ in 0..<100 {
                host.view.layoutSubtreeIfNeeded()
                if ready() { return }
                await Task.yield()
            }
            Issue.record("Sidebar did not settle")
        }
        await layout { descendant(NSTableView.self, in: host.view)?.numberOfRows == 3 }
        let table = try #require(descendant(NSTableView.self, in: host.view))
        let split = try #require(descendant(NSSplitView.self, in: host.view))
        let controller = try #require(split.delegate as? NSSplitViewController)
        let item = try #require(controller.splitViewItems.first { $0.behavior == .sidebar })
        #expect(item.collapseBehavior == .useConstraints)
        #expect(table.numberOfRows == 3)
        #expect(table.visibleRect.contains(table.rect(ofRow: 1)))
        table.selectRowIndexes([1], byExtendingSelection: false)
        await layout { model.browser.state != .empty }
        guard case .valid = model.browser.state else {
            Issue.record("Selecting Hello should open the example")
            return
        }
        model.create()
        await layout { table.numberOfRows == 4 && table.selectedRow == 3 }
        #expect(table.numberOfRows == 4)
        #expect(table.visibleRect.contains(table.rect(ofRow: 3)))
        #expect(table.selectedRow == 3)
        model.perform(.openExample)
        await layout { table.selectedRow == 1 }
        #expect(table.selectedRow == 1)
        table.selectRowIndexes([3], byExtendingSelection: false)
        await layout { model.browser.selected?.id == 1 }
        #expect(model.browser.selected?.id == 1)

        #expect(sidebar.menuTitle == "Hide Sidebar")
        let width = window.frame.width
        for hidden in [true, false] {
            item.isCollapsed = hidden
            await layout { sidebar.isVisible != hidden }
            #expect(item.isCollapsed == hidden)
            #expect(sidebar.isVisible != hidden)
            #expect(window.frame.width == width)
        }
        for hidden in [true, false] {
            sidebar.toggleFromMenu(reduceMotion: true)
            await layout { item.isCollapsed == hidden }
            #expect(sidebar.menuTitle == (hidden ? "Show Sidebar" : "Hide Sidebar"))
            #expect(item.isCollapsed == hidden)
            #expect(window.frame.width == width)
        }
        #expect(!window.isVisible)
    }
}
