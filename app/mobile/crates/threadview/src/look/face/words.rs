mod parts;
mod told;

use sidebar::{Activity, Attention, OperationPhase, RowKind};

use slotview::{Badges, Tone};
use ui::{FlickerSpinner, IconName};

use crate::look::face::Face;

pub(super) const WAITS: &str = "Waiting for you";
const WORKS: &str = "Working";

impl Face<'_> {
    pub(crate) fn words(&self) -> Option<String> {
        let state = match (self.attention, self.is_busy()) {
            (Attention::Needed, _) => Some(WAITS.to_owned()),
            (Attention::Unneeded, true) => Some(WORKS.to_owned()),
            (Attention::Unneeded, false) => None,
        };
        let subtitle = &self.row.subtitle;
        let lines = (0..subtitle.len()).filter_map(|at| subtitle.line(at));
        let lines = lines.map(|line| {
            let texts: Vec<&str> = line.iter().map(|part| part.text.as_str()).collect();
            texts.join(" ")
        });
        let told: Vec<String> = [self.failure(), self.place.map(str::to_owned), state]
            .into_iter()
            .flatten()
            .chain(self.row.waiting_move())
            .chain(lines.filter(|line| !line.is_empty()))
            .collect();
        (!told.is_empty()).then(|| told.join(", "))
    }

    pub(super) fn dots(&self) -> &'static str {
        FlickerSpinner::pattern_for(self.row.id.as_str())
    }

    pub(super) fn turns(&self) -> bool {
        let asks = self.row.kind == RowKind::Chat && self.attention == Attention::Needed;
        self.is_busy() && !asks
    }

    pub(super) fn is_busy(&self) -> bool {
        let runs = self
            .row
            .operation
            .as_ref()
            .is_some_and(|operation| operation.phase == OperationPhase::Running);
        runs || self.activity == Activity::Working
    }

    fn failure(&self) -> Option<String> {
        match &self.row.operation.as_ref()?.phase {
            OperationPhase::Failed { reason } => Some(reason.clone()),
            OperationPhase::Running => None,
        }
    }

    pub(super) fn lead(&self) -> Option<(IconName, Tone)> {
        let badge = Badges::new(&self.row.badges).lead()?;
        let icon = IconName::named(badge.icon.as_deref()?)?;
        Some((icon, badge.tone))
    }

    pub(super) fn sentence(&self) -> Option<String> {
        let waits = (self.attention == Attention::Needed).then(|| WAITS.to_owned());
        let moves = || self.row.waiting_move();
        self.failure().or(waits).or_else(moves)
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{Activity, Attention, Operation, OperationPhase, Row};

    use super::*;
    use crate::test_support::rows::thread;

    fn failed(reason: &str) -> Row {
        let mut row = thread("a", 0, "Sync");
        let reason = reason.to_owned();
        row.operation = Some(Operation {
            label: "Sync".to_owned(),
            phase: OperationPhase::Failed { reason },
            id: None,
            detail: None,
            dismissible: true,
        });
        row
    }

    fn moving(attention: Attention) -> Row {
        let mut row = in_state(Activity::Working, attention);
        row.pending_move = Some("feat".to_owned());
        row
    }

    fn in_state(
        activity: Activity,
        attention: Attention,
    ) -> Row {
        let mut row = thread("a", 0, "Sync");
        (row.activity, row.attention) = (activity, attention);
        row
    }

    #[test]
    fn a_row_says_in_words_what_its_marks_show() {
        let cases = [
            (in_state(Activity::Idle, Attention::Unneeded), None),
            (
                in_state(Activity::Working, Attention::Unneeded),
                Some(WORKS),
            ),
            (in_state(Activity::Working, Attention::Needed), Some(WAITS)),
            (failed("No provider"), Some("No provider")),
            (
                moving(Attention::Unneeded),
                Some("Working, Moving to feat after this turn"),
            ),
            (
                moving(Attention::Needed),
                Some("Waiting for you, Moving to feat after this turn"),
            ),
        ];
        for (row, wanted) in cases {
            assert_eq!(Face::of(&row).words().as_deref(), wanted, "{row:?}");
        }
    }

    #[test]
    fn a_found_row_says_where_it_is() {
        let row = in_state(Activity::Working, Attention::Unneeded);
        let face = Face {
            place: Some("home/crowbar"),
            ..Face::of(&row)
        };
        assert_eq!(face.words().as_deref(), Some("home/crowbar, Working"));
    }
}
