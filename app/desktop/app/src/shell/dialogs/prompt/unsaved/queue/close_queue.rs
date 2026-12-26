use std::collections::VecDeque;

use crate::shell::dialogs::prompt::unsaved::dialog::closing::Closing;
use crate::shell::dialogs::prompt::unsaved::dialog::pending_close::PendingClose;
use crate::shell::dialogs::prompt::unsaved::queue::close_request::CloseRequest;

#[derive(Debug, Default)]
pub(crate) struct CloseQueue {
    current: Option<PendingClose>,
    waiting: VecDeque<CloseRequest>,
}

impl CloseQueue {
    pub(crate) fn add(
        &mut self,
        request: CloseRequest,
    ) -> Option<CloseRequest> {
        let held = self.current.as_ref().map(PendingClose::closing);
        if held == Some(&request.closing) {
            return Some(request);
        }
        let mut queued = self.waiting.iter_mut();
        match queued.find(|other| other.closing == request.closing) {
            Some(waiting) => waiting.also_left(request.gone),
            None => self.waiting.push_back(request),
        }
        None
    }

    pub(crate) fn next(&mut self) -> Option<CloseRequest> {
        if self.current.is_some() {
            return None;
        }
        let staying = |request: &CloseRequest| !leaves(&request.closing);
        let first = self.waiting.iter().position(staying).unwrap_or_default();
        self.waiting.remove(first)
    }

    pub(crate) fn call_off_quit(&mut self) {
        self.waiting.retain(|request| !leaves(&request.closing));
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

const fn leaves(closing: &Closing) -> bool {
    matches!(closing, Closing::Quit | Closing::Window)
}

#[cfg(test)]
mod tests {
    use layout::{Command, TabId};

    use super::*;
    use crate::shell::dialogs::prompt::unsaved::dialog::closing::Closing;

    fn tab(id: u64) -> Closing {
        Closing::Panes(vec![Command::CloseTab { tab: TabId(id) }])
    }

    fn drain(queue: &mut CloseQueue) -> Vec<Closing> {
        std::iter::from_fn(|| queue.next())
            .map(|request| request.closing)
            .collect()
    }

    fn left(gone: &str) -> CloseRequest {
        CloseRequest {
            closing: tab(1),
            gone: vec![gone.to_owned()],
        }
    }

    fn nothing_is_next_while_a_question_is_held_and_each_close_waits_once() {
        let mut queue = CloseQueue::default();
        queue.hold(PendingClose::new(tab(1), Vec::new()));
        let asked = [tab(1), tab(2), Closing::Window, tab(2)]
            .map(|closing| queue.add(closing.into()).is_some());
        assert_eq!(asked, [true, false, false, false], "handed back");
        assert_eq!(queue.next(), None, "one question at a time");
        assert!(queue.take().is_some(), "answered");
        assert_eq!(drain(&mut queue), [tab(2), Closing::Window], "in order");
    }

    fn a_repeat_of_a_waiting_close_adds_the_spaces_it_left() {
        let mut queue = CloseQueue::default();
        let handed_back = ["a", "b", "a"].map(|gone| queue.add(left(gone)).is_some());
        assert_eq!(handed_back, [false; 3], "queued");
        let next = queue.next().expect("one request waits");
        assert_eq!(next.gone, ["a", "b"], "each once");
    }

    fn a_quit_runs_after_the_closes_queued_behind_it() {
        let mut queue = CloseQueue::default();
        queue.add(Closing::Quit.into());
        queue.add(tab(1).into());
        assert_eq!(drain(&mut queue), [tab(1), Closing::Quit]);
    }

    const CASES: [fn(); 3] = [
        nothing_is_next_while_a_question_is_held_and_each_close_waits_once,
        a_repeat_of_a_waiting_close_adds_the_spaces_it_left,
        a_quit_runs_after_the_closes_queued_behind_it,
    ];

    #[test]
    fn the_queue_asks_one_close_at_a_time_and_quits_last() {
        for case in CASES {
            case();
        }
    }
}
