use crate::page::Page;
use crate::page::sides::Sides;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct PagePlace {
    pub page: Page,
    pub x: f32,
    pub width: f32,
    pub sides: Sides,
    pub visible: bool,
    pub shade: f32,
}
