use gradient::SpaceTheme;

#[derive(Debug, Clone, PartialEq)]
pub enum ThemeEvent {
    Worn(SpaceTheme),
    Closed,
}
