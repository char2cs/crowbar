#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Reach {
    Fixed,
    Scrolls { back: bool, ahead: bool },
}
