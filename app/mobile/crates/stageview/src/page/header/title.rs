use gpui::AnyView;

use crate::page::header::words::Words;

#[derive(Debug, Clone)]
pub enum Title {
    Blank,
    Words(Words),
    View(AnyView),
}
