#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub enum ScopeSync {
    #[default]
    Pending,
    Ready,
}
