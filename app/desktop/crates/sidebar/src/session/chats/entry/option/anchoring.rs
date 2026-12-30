#[derive(Debug, Clone, Copy, Default, PartialEq, Eq)]
pub enum Anchoring {
    #[default]
    Loose,
    Anchored,
}
