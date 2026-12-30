use crate::page::Page;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct PagePlace {
    pub page: Page,
    pub x: f32,
    pub width: f32,
    pub visible: bool,
    pub shade: f32,
}
