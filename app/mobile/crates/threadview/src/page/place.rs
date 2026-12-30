use sidebar::RowId;

#[derive(Debug, Clone, PartialEq, Eq, Hash)]
pub(crate) enum Place {
    Home,
    Inside(RowId),
}
