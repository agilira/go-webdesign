// webkit.swift: opens a page in the WebKit of macOS, and prints what the
// element "measured" of it says.
import AppKit
import WebKit

let app = NSApplication.shared
app.setActivationPolicy(.prohibited)
let size = NSRect(x: 0, y: 0, width: 1280, height: 720)
let window = NSWindow(contentRect: size, styleMask: [.borderless], backing: .buffered, defer: false)
let view = WKWebView(frame: size)
window.contentView = view
window.orderFrontRegardless()

let file = URL(fileURLWithPath: CommandLine.arguments[1])
view.loadFileURL(file, allowingReadAccessTo: file.deletingLastPathComponent())

func ask() {
    view.evaluateJavaScript("document.getElementById('measured')?.value ?? ''") { said, _ in
        if let said = said as? String, !said.isEmpty {
            FileHandle.standardOutput.write(said.data(using: .utf8)!)
            exit(0)
        }
        DispatchQueue.main.asyncAfter(deadline: .now() + 0.1) { ask() }
    }
}
DispatchQueue.main.asyncAfter(deadline: .now() + 0.3) { ask() }
DispatchQueue.main.asyncAfter(deadline: .now() + 55) { exit(1) }
app.run()
