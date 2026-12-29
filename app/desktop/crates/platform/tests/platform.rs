#[cfg(target_os = "macos")]
#[path = "support/float_panel.rs"]
mod float_panel;
#[cfg(target_os = "macos")]
#[path = "support/key_gate.rs"]
mod key_gate;
#[cfg(target_os = "macos")]
#[path = "support/page_drags.rs"]
mod page_drags;
#[cfg(target_os = "macos")]
#[path = "support/page_keys.rs"]
mod page_keys;
#[cfg(target_os = "macos")]
#[path = "support/page_moves.rs"]
mod page_moves;
#[cfg(target_os = "macos")]
#[path = "support/scroll_monitor.rs"]
mod scroll_monitor;

#[cfg(target_os = "macos")]
fn main() -> Result<(), String> {
    if std::env::args().any(|arg| arg == "--ignored" || arg == "--include-ignored") {
        return appkit::run();
    }
    Ok(())
}

#[cfg(not(target_os = "macos"))]
fn main() {}

#[cfg(target_os = "macos")]
#[path = "macos.rs"]
mod appkit;
