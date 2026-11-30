#[derive(Debug, Clone, PartialEq, Eq)]
#[non_exhaustive]
pub enum Event {
    Go(String),
    Leave,
    Back,
    Forward,
    Reload,
    TogglePick,
}
