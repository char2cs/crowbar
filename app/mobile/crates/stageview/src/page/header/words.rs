use gpui::SharedString;
use slotview::Segment;

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub struct Words {
    pub name: SharedString,
    pub place: Vec<Segment>,
    pub opens: Option<SharedString>,
}
