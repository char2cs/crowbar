/// What a stage with no tab offers.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub enum EmptyStage {
    /// Nothing but the pane itself.
    #[default]
    Bare,
    /// A button that asks for a new thread.
    NewThread,
}
