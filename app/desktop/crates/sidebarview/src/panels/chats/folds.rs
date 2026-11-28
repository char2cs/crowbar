mod fold_line;

pub(crate) use fold_line::{FoldLine, nest};

use std::collections::{HashMap, HashSet};
use std::time::{Duration, Instant};

use sidebar::{Expansion, Row, RowId};
use ui::{CubicBezier, Glide, Motion};

const SPAN: Duration = Duration::from_millis(180);
const CURVE: CubicBezier = CubicBezier::new(0.42, 0.0, 0.58, 1.0);

pub(crate) fn resting_share(expansion: Expansion) -> f32 {
    match expansion {
        Expansion::Expanded => 1.0,
        Expansion::Collapsed => 0.0,
    }
}

#[derive(Debug, Default)]
pub(crate) struct Folds {
    rows: HashMap<RowId, Glide>,
}

impl Folds {
    pub(crate) fn forget_gone(
        &mut self,
        listed: &[Row],
    ) {
        let listed: HashSet<&RowId> = listed.iter().map(|row| &row.id).collect();
        self.rows.retain(|row, _| listed.contains(row));
    }

    pub(crate) fn share(
        &mut self,
        row: &RowId,
        expansion: Expansion,
        at: (Instant, Motion),
    ) -> f32 {
        let (now, motion) = at;
        let target = resting_share(expansion);
        let glide = self
            .rows
            .entry(row.clone())
            .or_insert_with(|| Glide::resting(target, SPAN, CURVE));
        if motion.is_reduced() {
            glide.snap(target);
        }
        glide.go_to(target, now, motion);
        glide.value(now, motion)
    }

    pub(crate) fn closing(
        &self,
        now: Instant,
        motion: Motion,
    ) -> HashSet<RowId> {
        self.rows
            .iter()
            .filter(|(_, glide)| glide.target() < 1.0 && glide.is_running(now, motion))
            .map(|(row, _)| row.clone())
            .collect()
    }

    pub(crate) fn moves(
        &self,
        row: &RowId,
        at: (Instant, Motion),
    ) -> bool {
        let (now, motion) = at;
        let glide = self.rows.get(row);
        glide.is_some_and(|glide| glide.is_running(now, motion))
    }

    pub(crate) fn is_moving(
        &self,
        at: (Instant, Motion),
    ) -> bool {
        let (now, motion) = at;
        self.rows
            .values()
            .any(|glide| glide.is_running(now, motion))
    }
}

#[cfg(test)]
mod tests {
    use std::time::{Duration, Instant};

    use super::*;
    use crate::test_support::prelude::{Command, DemoShell, TestAppContext, open};

    fn after(
        start: Instant,
        millis: u64,
    ) -> (Instant, Motion) {
        (start + Duration::from_millis(millis), Motion::default())
    }

    #[test]
    fn a_closing_row_stays_held_until_180ms() {
        let (mut folds, row, start) = (Folds::default(), RowId::from("repo"), Instant::now());
        folds.share(&row, Expansion::Expanded, after(start, 0));
        folds.share(&row, Expansion::Collapsed, after(start, 0));
        let (now, motion) = after(start, 90);
        let share = folds.share(&row, Expansion::Collapsed, (now, motion));
        assert!(share > 0.0 && share < 1.0, "{share}");
        assert!(folds.closing(now, motion).contains(&row), "held");
        let (now, motion) = after(start, 180);
        let share = folds.share(&row, Expansion::Collapsed, (now, motion));
        assert_eq!(share, 0.0);
        assert!(!folds.closing(now, motion).contains(&row), "released");
    }

    #[test]
    fn a_first_sighting_is_already_at_rest() {
        let cases = [(Expansion::Expanded, 1.0), (Expansion::Collapsed, 0.0)];
        for (expansion, wanted) in cases {
            let (mut folds, row) = (Folds::default(), RowId::from("repo"));
            let at = after(Instant::now(), 0);
            assert_eq!(folds.share(&row, expansion, at), wanted, "{expansion:?}");
            assert!(!folds.moves(&row, at) && !folds.is_moving(at), "at rest");
        }
    }

    #[gpui::test]
    fn a_deleted_row_leaves_no_fold_behind(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let folder = RowId::from("folder");
        let remembered = |cx: &mut gpui::VisualTestContext| {
            sidebar.read_with(cx, |this, _| this.folds.rows.contains_key(&folder))
        };
        assert!(remembered(cx), "a drawn parent");
        sidebar.update(cx, |this, cx| {
            this.send(Command::CommitRemoval(folder.clone()), cx);
        });
        cx.run_until_parked();
        assert!(!remembered(cx), "pruned with its row");
    }

    #[test]
    fn reduced_motion_folds_at_once() {
        let (mut folds, row) = (Folds::default(), RowId::from("repo"));
        let at = (Instant::now(), Motion::reduced());
        folds.share(&row, Expansion::Expanded, at);
        assert_eq!(folds.share(&row, Expansion::Collapsed, at), 0.0);
        assert!(!folds.is_moving(at) && folds.closing(at.0, at.1).is_empty());
    }
}
