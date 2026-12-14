use crate::extension::opens::Opens;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ExtensionCommand {
    pub extension: String,
    pub id: String,
    pub chord: String,
    pub opens: Option<Opens>,
}
