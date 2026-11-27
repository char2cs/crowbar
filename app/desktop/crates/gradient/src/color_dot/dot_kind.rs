#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub enum DotKind {
    #[default]
    Free,
    ExplicitLightness,
    ExplicitBlackWhite,
}
