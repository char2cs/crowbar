#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[non_exhaustive]
pub enum KeyboardNews {
    Text,
    Selection,
    Wanted,
}
