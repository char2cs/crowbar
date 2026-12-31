use gpui::AnyView;

use crate::page::header::words::Words;

#[derive(Debug, Clone)]
pub enum Title {
    Words(Words),
    View(AnyView),
}
