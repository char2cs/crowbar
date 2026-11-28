#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum ButtonState {
    Ready,
    Chosen,
    Disabled,
}
