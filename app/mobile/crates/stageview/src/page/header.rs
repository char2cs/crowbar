use crate::page::header_button::HeaderButton;
use crate::page::title::Title;

#[derive(Debug, Clone)]
pub struct Header {
    pub title: Title,
    pub buttons: Vec<HeaderButton>,
}
