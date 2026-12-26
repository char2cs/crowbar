#[derive(Debug, PartialEq, Eq)]
pub(super) enum Step {
    Continue,
    DaemonClosed,
    Cancelled,
}
