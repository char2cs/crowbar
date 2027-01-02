use gradient::Backing;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ThemeOpening {
    pub space: Option<String>,
    pub title: String,
    pub backing: Backing,
}
