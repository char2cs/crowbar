#[derive(Debug, Clone, PartialEq, Eq)]
pub struct OwnedFolder {
    pub space: String,
    pub folder: String,
}

impl OwnedFolder {
    pub(crate) fn new(
        space: &str,
        folder: &str,
    ) -> Self {
        Self {
            space: space.to_owned(),
            folder: folder.to_owned(),
        }
    }
}
