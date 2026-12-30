#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Landing {
    Shown,
    Refused(editor::OpenFailure),
    Quiet,
}
