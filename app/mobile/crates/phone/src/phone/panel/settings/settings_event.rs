#[derive(Debug, Clone, PartialEq, Eq)]
pub enum SettingsEvent {
    ExtensionPage {
        extension: String,
        name: String,
        entry: String,
    },
    Closed,
}
