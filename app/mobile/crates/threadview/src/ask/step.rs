#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum Step {
    Chosen,
    Moved,
    Asked,
}
