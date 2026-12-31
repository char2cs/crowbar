use gradient::Backing;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ThemeOpening {
    pub space: String,
    pub title: String,
    pub backing: Backing,
}
