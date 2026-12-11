use serde::Deserialize;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default, Deserialize)]
#[serde(rename_all = "lowercase")]
pub(crate) enum FolderStateKind {
    #[default]
    Ready,
    Busy,
    Failed,
}
