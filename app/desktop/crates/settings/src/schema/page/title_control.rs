use crate::schema::block::ButtonSpec;

#[derive(Debug, Clone, PartialEq)]
pub enum TitleControl {
    Button(Box<ButtonSpec>),
    ExtensionSwitch(String),
}
