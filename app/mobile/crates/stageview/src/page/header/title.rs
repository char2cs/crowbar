use gpui::{AnyView, SharedString};

#[derive(Debug, Clone)]
pub enum Title {
    Words {
        name: SharedString,
        place: Option<SharedString>,
    },
    View(AnyView),
}
