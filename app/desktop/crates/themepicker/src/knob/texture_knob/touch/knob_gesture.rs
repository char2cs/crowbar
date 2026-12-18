#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub(in super::super) enum KnobGesture {
    #[default]
    Idle,
    Pressed,
    Turning,
}
