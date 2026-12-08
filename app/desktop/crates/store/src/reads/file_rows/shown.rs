use crate::live::ChatPanel;
use crate::live::Expansions;

#[derive(Clone, Copy)]
pub(super) struct Shown<'a> {
    pub(super) panel: &'a ChatPanel,
    pub(super) open: &'a Expansions,
    pub(super) workspace: &'a str,
}
