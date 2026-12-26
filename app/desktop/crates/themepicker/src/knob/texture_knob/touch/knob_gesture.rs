#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub(crate) enum KnobGesture {
    #[default]
    Idle,
    Pressed,
    Turning,
}
