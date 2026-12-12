use crate::shell::switcher::SpaceIcon;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum IconChoice {
    Set(SpaceIcon),
    Source(String),
}
