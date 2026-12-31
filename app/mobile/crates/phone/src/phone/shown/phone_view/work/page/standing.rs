use gpui::Entity;
use stageview::{WebPage, Words};

#[derive(Debug)]
pub(crate) struct Standing {
    pub(super) thread: String,
    pub(super) words: Words,
    pub(super) page: Entity<WebPage>,
}
