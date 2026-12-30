#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct TouchPlace {
    pub(crate) rank: u8,
    pub(crate) label: &'static str,
}
