#[derive(Debug, PartialEq, Eq)]
pub(crate) enum Line {
    Row(usize),
    Draft,
}
