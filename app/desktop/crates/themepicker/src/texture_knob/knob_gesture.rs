#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub(super) enum KnobGesture {
    #[default]
    Idle,
    Pressed,
    Turning,
}
