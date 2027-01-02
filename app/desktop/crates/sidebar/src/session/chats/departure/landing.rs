#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(super) enum Landing {
    InPlace,
    LastUnder(Option<usize>),
}
