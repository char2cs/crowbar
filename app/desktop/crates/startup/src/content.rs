/// Whether what the shell shows behind the gate has arrived.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub enum Content {
    /// Not yet, so the logo stays up.
    Loading,
    /// It is there to be seen.
    #[default]
    Ready,
}
