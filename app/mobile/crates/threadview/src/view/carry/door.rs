use sidebar::RowId;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum Door {
    Back,
    Into(RowId),
}
