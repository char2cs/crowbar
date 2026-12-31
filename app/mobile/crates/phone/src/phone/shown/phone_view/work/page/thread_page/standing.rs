use stageview::{Body, Words};
use store::extensions::ViewTarget;

#[derive(Debug)]
pub(crate) struct Standing {
    pub(super) thread: String,
    pub(super) words: Words,
    pub(crate) off: Option<ViewTarget>,
    pub(super) body: Body,
}
