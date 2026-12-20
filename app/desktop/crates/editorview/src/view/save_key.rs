use gpui::actions;

actions!(editorview, [Save]);

pub(crate) const CONTEXT: &str = "CrowbarEditor";
#[cfg(target_os = "macos")]
pub(crate) const CHORD: &str = "cmd-s";
#[cfg(not(target_os = "macos"))]
pub(crate) const CHORD: &str = "ctrl-s";
