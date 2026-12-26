use sidebar::{DemoShell, ExtensionPanel, Mode, PanelEntry};

pub(crate) fn changes_mode() -> Mode {
    Mode::Extension(ExtensionPanel::new("git", "changes"))
}

pub(crate) fn with_changes_panel(data: DemoShell) -> DemoShell {
    data.with_panels(vec![PanelEntry::new(
        ExtensionPanel::new("git", "changes"),
        "Changes",
        "git-branch",
        "ui/changes.html",
    )])
}
