#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub(crate) enum UnpairedHosts {
    #[default]
    Offline,
    Named,
}
