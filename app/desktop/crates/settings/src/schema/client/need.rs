#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Need {
    Window,
    Keyboard,
    Files,
    DenseRows,
}
