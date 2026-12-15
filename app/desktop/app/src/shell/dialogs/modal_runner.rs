mod closing;
mod follow_up;
mod modal_run;
mod page_of;
mod refusal;
#[cfg(test)]
pub(crate) mod test_support;
mod waiting;

use sidebar::RowId;

pub(crate) use closing::Closing;
pub(crate) use follow_up::{FollowUp, Then};
pub(crate) use modal_run::ModalRun;
pub(crate) use page_of::{attribution_of, page_of};
pub(crate) use refusal::Refusal;
pub(crate) use waiting::Waiting;

#[derive(Debug, Default)]
pub(crate) struct ModalRunner {
    waiting: Vec<Waiting>,
}

impl ModalRunner {
    pub(crate) fn wait(
        &mut self,
        waiting: Waiting,
    ) {
        self.waiting.retain(|held| held.row != waiting.row);
        self.waiting.push(waiting);
    }

    pub(crate) fn take(
        &mut self,
        row: &RowId,
    ) -> Option<Waiting> {
        let at = self.waiting.iter().position(|held| &held.row == row)?;
        Some(self.waiting.remove(at))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_row_waits_once_and_is_taken_once() {
        let mut runner = ModalRunner::default();
        assert!(runner.take(&RowId::from("f")).is_none());
        let waiting = |on_close: &str| Waiting {
            row: RowId::from("f"),
            opening: test_support::opening(Some(on_close), None),
        };
        runner.wait(waiting("a"));
        runner.wait(waiting("b"));
        let taken = runner
            .take(&RowId::from("f"))
            .and_then(|held| held.opening.on_close);
        assert_eq!(taken.as_deref(), Some("b"));
        assert!(runner.take(&RowId::from("f")).is_none());
    }
}
