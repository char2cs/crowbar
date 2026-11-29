use std::collections::VecDeque;

use crate::shell::dialogs::unsaved::close_request::CloseRequest;
use crate::shell::dialogs::unsaved::pending_close::PendingClose;

#[derive(Debug, Default)]
pub(crate) struct CloseQueue {
    current: Option<PendingClose>,
    waiting: VecDeque<CloseRequest>,
}

impl CloseQueue {
    pub(crate) fn add(
        &mut self,
        request: CloseRequest,
    ) {
        let held = self.current.as_ref().map(PendingClose::closing);
        let queued = self.waiting.iter().map(|other| &other.closing);
        let known = held
            .into_iter()
            .chain(queued)
            .any(|closing| *closing == request.closing);
        if !known {
            self.waiting.push_back(request);
        }
    }

    pub(crate) fn next(&mut self) -> Option<CloseRequest> {
        if self.current.is_some() {
            return None;
        }
        self.waiting.pop_front()
    }

    pub(crate) fn hold(
        &mut self,
        pending: PendingClose,
    ) {
        self.current = Some(pending);
    }

    pub(crate) fn take(&mut self) -> Option<PendingClose> {
        self.current.take()
    }

    pub(crate) fn current(&self) -> Option<&PendingClose> {
        self.current.as_ref()
    }
}

#[cfg(test)]
mod tests {
    use layout::{Command, TabId};

    use super::*;
    use crate::shell::dialogs::unsaved::closing::Closing;

    fn tab(id: u64) -> Closing {
        Closing::Panes(vec![Command::CloseTab { tab: TabId(id) }])
    }

    fn drain(queue: &mut CloseQueue) -> Vec<Closing> {
        std::iter::from_fn(|| queue.next())
            .map(|request| request.closing)
            .collect()
    }

    #[test]
    fn nothing_is_next_while_a_question_is_held_and_each_close_waits_once() {
        let mut queue = CloseQueue::default();
        queue.hold(PendingClose::new(tab(1), Vec::new()));
        for closing in [tab(1), tab(2), Closing::Window, tab(2)] {
            queue.add(closing.into());
        }
        assert_eq!(queue.next(), None, "one question at a time");
        assert!(queue.take().is_some(), "answered");
        assert_eq!(drain(&mut queue), [tab(2), Closing::Window], "in order");
    }
}
