#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum PageCaller {
    Unstated,
    ShellPage,
    OwnPage(String),
    Sandboxed,
    Stranger,
}
