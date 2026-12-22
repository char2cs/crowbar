use protocol::PaneId;
use webview::Snapshot;

use crate::pane_host::media::picture::page_notice::PageNotice;
use crate::pane_host::media::picture::ticket::Ticket;

#[derive(Debug)]
pub(crate) struct Pictures {
    sink: async_channel::Sender<PageNotice>,
    notices: async_channel::Receiver<PageNotice>,
    issued: u64,
}

fn tell(
    sink: &async_channel::Sender<PageNotice>,
    notice: PageNotice,
) {
    if let Err(error) = sink.try_send(notice) {
        tracing::debug!(%error, "a page's picture outlived its pane host");
    }
}

impl Default for Pictures {
    fn default() -> Self {
        let (sink, notices) = async_channel::unbounded();
        Self {
            sink,
            notices,
            issued: 0,
        }
    }
}

impl Pictures {
    pub(crate) fn notices(&self) -> async_channel::Receiver<PageNotice> {
        self.notices.clone()
    }

    pub(crate) fn issue(&mut self) -> Ticket {
        self.issued += 1;
        Ticket(self.issued)
    }

    pub(crate) fn on_capture(
        &self,
        pane: &PaneId,
        ticket: Ticket,
    ) -> impl FnOnce(Option<Snapshot>) + Send + 'static {
        let (sink, pane) = (self.sink.clone(), pane.clone());
        move |shot| tell(&sink, PageNotice::Captured { pane, ticket, shot })
    }

    pub(crate) fn on_reveal(
        &self,
        pane: &PaneId,
        ticket: Ticket,
    ) -> impl FnOnce() + Send + 'static {
        let (sink, pane) = (self.sink.clone(), pane.clone());
        move || tell(&sink, PageNotice::Revealed { pane, ticket })
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_answer_comes_back_as_a_notice_for_its_pane_and_ticket() {
        let mut pictures = Pictures::default();
        let pane = PaneId::new("p1").unwrap();
        let (first, second) = (pictures.issue(), pictures.issue());
        assert_ne!(first, second, "tickets are never reused");
        pictures.on_capture(&pane, first)(None);
        pictures.on_reveal(&pane, second)();
        let heard: Vec<PageNotice> =
            std::iter::from_fn(|| pictures.notices().try_recv().ok()).collect();
        assert!(
            matches!(&heard[..], [
                PageNotice::Captured { ticket: captured, shot: None, .. },
                PageNotice::Revealed { ticket: revealed, .. },
            ] if captured == &first && revealed == &second),
            "{heard:?}"
        );
    }
}
