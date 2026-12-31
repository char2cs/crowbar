pub(crate) mod header_button;
pub(crate) mod title;
pub(crate) mod words;

use crate::page::header::header_button::HeaderButton;
use crate::page::header::title::Title;

#[derive(Debug, Clone)]
pub struct Header {
    pub title: Title,
    pub buttons: Vec<HeaderButton>,
}
