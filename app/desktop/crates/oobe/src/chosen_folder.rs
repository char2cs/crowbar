/// The folder the first space is to be made from.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ChosenFolder {
    /// Its absolute path.
    pub path: String,
    /// What the space will be called.
    pub name: String,
}
