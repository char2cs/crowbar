#[derive(Debug, Clone, PartialEq, Eq)]
pub enum SettingsEvent {
    AddHost,
    Host(String),
    Theme,
    ExtensionPage {
        extension: String,
        name: String,
        entry: String,
    },
    Closed,
}
