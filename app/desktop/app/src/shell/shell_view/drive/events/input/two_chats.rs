#![cfg(test)]

use protocol::PaneId;

use crate::shell::shell_view::test_support::Opened;

pub(super) struct TwoChats {
    pub(super) opened: Opened,
    pub(super) first: PaneId,
    pub(super) second: PaneId,
}
