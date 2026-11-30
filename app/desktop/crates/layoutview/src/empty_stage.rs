#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub enum EmptyStage {
    #[default]
    Bare,
    NewThread,
}
