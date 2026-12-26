#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) enum Heading {
    Pulling,
    Open,
    Leaving(f32),
}
