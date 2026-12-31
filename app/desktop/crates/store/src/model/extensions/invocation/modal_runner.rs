pub(crate) mod closing;
pub(crate) mod modal_run;
pub(crate) mod waiting;

use sidebar::{Command, RowId};

use crate::extensions::invocation::modal_runner::waiting::Waiting;

#[derive(Debug, Default)]
pub struct ModalRunner {
    waiting: Vec<Waiting>,
}

impl ModalRunner {
    pub fn wait(
        &mut self,
        waiting: Waiting,
    ) {
        self.waiting.retain(|held| held.row != waiting.row);
        self.waiting.push(waiting);
    }

    pub fn take(
        &mut self,
        row: &RowId,
    ) -> Option<Waiting> {
        let at = self.waiting.iter().position(|held| &held.row == row)?;
        Some(self.waiting.remove(at))
    }

    pub fn refused(
        &mut self,
        row: &RowId,
        (held, reason): (Option<&Command>, &str),
    ) -> Option<Waiting> {
        self.take(row).filter(|waiting| {
            held == Some(&waiting.held_command()) && waiting.refused_for_its_reason(reason)
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::opening;

    #[test]
    fn a_row_waits_once_and_is_taken_once() {
        let mut runner = ModalRunner::default();
        assert!(runner.take(&RowId::from("f")).is_none());
        let waiting = |on_close: &str| Waiting {
            row: RowId::from("f"),
            opening: opening(Some(on_close), None),
        };
        runner.wait(waiting("a"));
        runner.wait(waiting("b"));
        let taken = runner
            .take(&RowId::from("f"))
            .and_then(|held| held.opening.on_close);
        assert_eq!(taken.as_deref(), Some("b"));
        assert!(runner.take(&RowId::from("f")).is_none());
    }

    #[test]
    fn a_refused_row_opens_its_dialog_only_for_the_reason_it_waits_for() {
        const RISK: &str = "work-at-risk: 2 files";
        let row = RowId::from("f");
        let waiting = Waiting {
            row: row.clone(),
            opening: opening(None, Some("work-at-risk")),
        };
        let own = waiting.held_command();
        let other = Command::CommitRemoval(row.clone());
        let cases = [
            (Some(&own), RISK, true),
            (Some(&own), "the host is busy", false),
            (Some(&other), RISK, false),
            (None, RISK, false),
        ];
        for (held, reason, opens) in cases {
            let mut runner = ModalRunner::default();
            runner.wait(waiting.clone());
            let refused = runner.refused(&row, (held, reason));
            assert_eq!(refused.is_some(), opens, "{held:?} {reason}");
            assert!(runner.take(&row).is_none(), "it no longer waits");
        }
    }
}
