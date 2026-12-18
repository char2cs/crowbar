use protocol::PaneId;

use crate::panes::strip::tracking::dirty::dirty_panes::DirtyPanes;
use crate::shell::dialogs::prompt::unsaved::dialog::closing::Closing;
use crate::shell::dialogs::prompt::unsaved::queue::close_choice::CloseChoice;
use crate::shell::dialogs::prompt::unsaved::queue::close_step::CloseStep;

#[derive(Debug, PartialEq)]
pub(crate) struct PendingClose {
    closing: Closing,
    dirty: Vec<PaneId>,
    discarded: Vec<PaneId>,
    saving: bool,
}

impl PendingClose {
    pub(crate) fn new(
        closing: Closing,
        dirty: Vec<PaneId>,
    ) -> Self {
        Self {
            closing,
            dirty,
            discarded: Vec::new(),
            saving: false,
        }
    }

    pub(crate) fn dirty(&self) -> &[PaneId] {
        &self.dirty
    }

    pub(crate) fn closing(&self) -> &Closing {
        &self.closing
    }

    pub(crate) const fn is_saving(&self) -> bool {
        self.saving
    }

    pub(crate) fn abandon(
        self,
        pane: &PaneId,
    ) -> CloseStep<Self> {
        let awaited = self.saving && self.dirty.contains(pane);
        if !awaited {
            return CloseStep::Wait(self);
        }
        self.cancelled()
    }

    pub(crate) fn choose(
        mut self,
        choice: CloseChoice,
        flags: &DirtyPanes,
    ) -> CloseStep<Self> {
        match choice {
            CloseChoice::Cancel => self.cancelled(),
            CloseChoice::Discard => {
                self.discarded.append(&mut self.dirty);
                self.finish(flags)
            },
            CloseChoice::Save => {
                self.saving = true;
                self.settle(flags)
            },
        }
    }

    fn cancelled(self) -> CloseStep<Self> {
        match self.closing {
            Closing::Departed(commands) => CloseStep::Run(Closing::Rescue(commands), Vec::new()),
            _ => CloseStep::Stop,
        }
    }

    pub(crate) fn settle(
        self,
        flags: &DirtyPanes,
    ) -> CloseStep<Self> {
        let unsaved = self.dirty.iter().any(|pane| flags.contains(pane));
        if self.saving && !unsaved {
            return self.finish(flags);
        }
        CloseStep::Wait(self)
    }

    fn finish(
        self,
        flags: &DirtyPanes,
    ) -> CloseStep<Self> {
        if !matches!(self.closing, Closing::Window | Closing::Quit) {
            return CloseStep::Run(self.closing, Vec::new());
        }
        let mut unasked = flags.all();
        unasked.retain(|pane| !self.discarded.contains(pane));
        if unasked.is_empty() {
            return CloseStep::Run(self.closing, self.discarded);
        }
        CloseStep::Ask(Self {
            dirty: unasked,
            saving: false,
            ..self
        })
    }
}

#[cfg(test)]
mod tests {
    use layout::{Command, TabId};

    use super::*;

    fn pane(id: &str) -> PaneId {
        PaneId::new(id).unwrap()
    }

    fn asked(flags: &DirtyPanes) -> PendingClose {
        flags.mark(pane("a"));
        let closing = Closing::Panes(vec![Command::CloseTab { tab: TabId(1) }]);
        PendingClose::new(closing, vec![pane("a")])
    }

    #[derive(Debug, PartialEq)]
    enum Outcome {
        Closed,
        Waiting,
        Asked,
        Dropped,
    }

    fn outcome(step: &CloseStep<PendingClose>) -> Outcome {
        match step {
            CloseStep::Run(..) => Outcome::Closed,
            CloseStep::Wait(_) => Outcome::Waiting,
            CloseStep::Ask(_) => Outcome::Asked,
            CloseStep::Stop => Outcome::Dropped,
        }
    }

    struct Case {
        name: &'static str,
        choice: CloseChoice,
        still_dirty: bool,
        expected: Outcome,
    }

    const CASES: [Case; 4] = [
        Case {
            name: "cancel",
            choice: CloseChoice::Cancel,
            still_dirty: true,
            expected: Outcome::Dropped,
        },
        Case {
            name: "discard",
            choice: CloseChoice::Discard,
            still_dirty: true,
            expected: Outcome::Closed,
        },
        Case {
            name: "save with work unsaved",
            choice: CloseChoice::Save,
            still_dirty: true,
            expected: Outcome::Waiting,
        },
        Case {
            name: "save of a pane already clean",
            choice: CloseChoice::Save,
            still_dirty: false,
            expected: Outcome::Closed,
        },
    ];

    fn answered(case: &Case) -> CloseStep<PendingClose> {
        let flags = DirtyPanes::default();
        let question = asked(&flags);
        if !case.still_dirty {
            flags.clear(&pane("a"));
        }
        question.choose(case.choice, &flags)
    }

    #[test]
    fn each_answer_closes_waits_or_drops_the_close() {
        for case in CASES {
            assert_eq!(outcome(&answered(&case)), case.expected, "{}", case.name);
        }
    }

    #[test]
    fn only_a_window_or_app_close_names_the_drafts_its_discard_drops() {
        let tab = Closing::Panes(vec![Command::CloseTab { tab: TabId(1) }]);
        let cases = [
            (Closing::Window, vec![pane("a")]),
            (Closing::Quit, vec![pane("a")]),
            (tab, Vec::new()),
        ];
        for (closing, dropped) in cases {
            let pending = PendingClose::new(closing.clone(), vec![pane("a")]);
            let step = pending.choose(CloseChoice::Discard, &DirtyPanes::default());
            assert_eq!(step, CloseStep::Run(closing, dropped));
        }
    }

    fn answered_twice(closing: Closing) -> [Outcome; 2] {
        let flags = DirtyPanes::default();
        flags.mark(pane("a"));
        let question = PendingClose::new(closing, vec![pane("a")]);
        flags.mark(pane("b"));
        let step = question.choose(CloseChoice::Discard, &flags);
        let first = outcome(&step);
        let CloseStep::Ask(again) = step else {
            return [first, Outcome::Dropped];
        };
        assert_eq!(again.dirty(), [pane("b")], "only what was not asked");
        let second = outcome(&again.choose(CloseChoice::Discard, &flags));
        [first, second]
    }

    #[test]
    fn only_a_window_or_app_close_asks_again_about_work_it_never_listed() {
        let tab = Closing::Panes(vec![Command::CloseTab { tab: TabId(1) }]);
        let cases = [
            (Closing::Window, [Outcome::Asked, Outcome::Closed]),
            (Closing::Quit, [Outcome::Asked, Outcome::Closed]),
            (tab, [Outcome::Closed, Outcome::Dropped]),
        ];
        for (closing, expected) in cases {
            assert_eq!(answered_twice(closing.clone()), expected, "{closing:?}");
        }
    }

    #[test]
    fn cancelling_over_departed_chats_still_closes_but_rescues_the_unsaved_text() {
        let commands = vec![Command::CloseTab { tab: TabId(1) }];
        let departed = Closing::Departed(commands.clone());
        let pending = PendingClose::new(departed, vec![pane("a")]);
        let step = pending.choose(CloseChoice::Cancel, &DirtyPanes::default());
        let rescue = Closing::Rescue(commands);
        assert_eq!(step, CloseStep::Run(rescue, Vec::new()));
    }

    fn saving_after(choice: CloseChoice) -> PendingClose {
        let flags = DirtyPanes::default();
        let CloseStep::Wait(saving) = asked(&flags).choose(choice, &flags) else {
            panic!("a dirty pane must be saved first");
        };
        saving
    }

    #[test]
    fn only_an_awaited_save_that_fails_gives_the_close_up() {
        let cases = [("a", Outcome::Dropped), ("b", Outcome::Waiting)];
        for (failed, expected) in cases {
            let saving = saving_after(CloseChoice::Save);
            assert!(saving.is_saving(), "{failed}");
            let step = saving.abandon(&pane(failed));
            assert_eq!(outcome(&step), expected, "{failed}");
        }
        let unanswered = asked(&DirtyPanes::default());
        let step = unanswered.abandon(&pane("a"));
        assert_eq!(outcome(&step), Outcome::Waiting, "the dialog is still up");
    }

    #[test]
    fn a_saving_close_waits_for_clean_panes_and_an_unanswered_question_never_closes() {
        let flags = DirtyPanes::default();
        let CloseStep::Wait(saving) = asked(&flags).choose(CloseChoice::Save, &flags) else {
            panic!("a dirty pane must be saved first");
        };
        let CloseStep::Wait(saving) = saving.settle(&flags) else {
            panic!("a failed save keeps the pane open");
        };
        flags.clear(&pane("a"));
        assert_eq!(outcome(&saving.settle(&flags)), Outcome::Closed);
        let unanswered = asked(&flags);
        flags.clear(&pane("a"));
        assert_eq!(outcome(&unanswered.settle(&flags)), Outcome::Waiting);
    }
}
