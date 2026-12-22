#![cfg(test)]

use protocol::PaneId;

use crate::shell::shell_view::test_support::Opened;

pub(super) struct SplitBehindModal {
    pub(super) opened: Opened,
    pub(super) behind: PaneId,
    pub(super) page: PaneId,
}
