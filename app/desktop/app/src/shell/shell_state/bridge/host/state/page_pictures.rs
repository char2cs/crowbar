use panehost::{FrozenPage, PageNotice, Ticket};
use protocol::PaneId;

use crate::shell::shell_state::ShellState;

impl ShellState {
    pub(crate) fn hear_page(
        &mut self,
        notice: PageNotice,
    ) {
        if let Err(error) = self.host.take_notice(notice) {
            tracing::warn!(%error, "a page's picture could not stand in for it");
        }
    }

    pub(crate) fn page_painted(
        &mut self,
        pane: &PaneId,
        ticket: Ticket,
    ) {
        if let Err(error) = self.host.painted(pane, ticket) {
            tracing::warn!(%error, "a page could not hide behind its picture");
        }
    }

    pub(crate) fn frozen_pages(&self) -> Vec<FrozenPage> {
        self.host.frozen_pages()
    }
}

#[cfg(test)]
mod tests {
    use crate::system::test_support::{covered_chat, shell_rig};

    #[test]
    fn a_covered_chat_is_pictured_then_hidden_once_its_picture_is_painted() {
        let mut rig = shell_rig();
        let chat = covered_chat(&mut rig);
        let pages = rig.shell.frozen_pages();
        let painting: Vec<(bool, _)> = pages
            .iter()
            .map(|page| (page.settled, &page.at.pane))
            .collect();
        assert_eq!(painting, [(false, &chat)], "drawn, the page still live");
        rig.shell.page_painted(&chat, pages[0].ticket);
        let settled: Vec<bool> = rig
            .shell
            .frozen_pages()
            .iter()
            .map(|page| page.settled)
            .collect();
        assert_eq!(settled, [true], "hidden behind it");
    }
}
