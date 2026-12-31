use sidebar::ExtensionPanel;

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub enum Section {
    #[default]
    Files,
    Panel(ExtensionPanel),
}
