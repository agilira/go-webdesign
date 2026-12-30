"""Opens an HTML file in an offscreen WebKitGTK window and prints what the
page leaves in its <textarea id="measured">. Used by engine_test.go."""
import sys

import gi

gi.require_version("Gtk", "4.0")
gi.require_version("WebKit", "6.0")
from gi.repository import GLib, Gtk, WebKit

Gtk.init()
loop = GLib.MainLoop()
view = WebKit.WebView()
window = Gtk.Window(default_width=1280, default_height=800)
window.set_child(view)
window.present()


def said(v, result):
    text = v.evaluate_javascript_finish(result).to_string()
    if text:
        print(text)
        loop.quit()
    else:
        GLib.timeout_add(100, ask)


def ask():
    view.evaluate_javascript("document.querySelector('#measured')?.value ?? ''", -1, None, None, None, said)
    return False


view.load_uri("file://" + sys.argv[1])
GLib.timeout_add(300, ask)
GLib.timeout_add_seconds(55, loop.quit)
loop.run()
