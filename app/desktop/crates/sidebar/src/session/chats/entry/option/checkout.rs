#[derive(Debug, Clone, Copy, Default, PartialEq, Eq)]
pub enum Checkout {
    #[default]
    Usable,
    Missing,
}
