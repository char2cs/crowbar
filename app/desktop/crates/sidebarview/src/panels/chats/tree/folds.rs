mod fold;
mod fold_line;

pub(crate) use fold_line::{FoldLine, nest};

use std::collections::{HashMap, HashSet};
use std::time::{Duration, Instant};

use fold::Fold;
use sidebar::{Expansion, RowId};
use ui::{CubicBezier, Glide, Motion};

const SPAN: Duration = Duration::from_millis(180);
const CURVE: CubicBezier = CubicBezier::new(0.42, 0.0, 0.58, 1.0);
pub(crate) const GLIDE_ROWS: usize = 64;

pub(crate) fn resting_share(expansion: Expansion) -> f32 {
    match expansion {
        Expansion::Expanded => 1.0,
        Expansion::Collapsed => 0.0,
    }
}

#[derive(Debug, Default)]
pub(crate) struct Folds {
    rows: HashMap<RowId, Fold>,
}

impl Folds {
    pub(crate) fn share(
        &mut self,
        row: &RowId,
        (expansion, at): (Expansion, usize),
        time: (Instant, Motion),
    ) -> f32 {
        let (now, motion) = time;
        let target = resting_share(expansion);
        let fold = self.rows.entry(row.clone()).or_insert_with(|| Fold {
            glide: Glide::resting(target, SPAN, CURVE),
            at,
        });
        fold.at = at;
        Self::settle(&mut fold.glide, target, time);
        fold.glide.value(now, motion)
    }

    pub(crate) fn retarget(
        &mut self,
        expansion_of: impl Fn(&RowId) -> Option<Expansion>,
        time: (Instant, Motion),
    ) {
        let listed = self.rows.iter_mut();
        for (expansion, fold) in listed.filter_map(|(row, fold)| Some((expansion_of(row)?, fold))) {
            Self::settle(&mut fold.glide, resting_share(expansion), time);
        }
    }

    pub(crate) fn keep_seen(
        &mut self,
        seen: &HashSet<RowId>,
        time: (Instant, Motion),
    ) {
        let (now, motion) = time;
        self.rows
            .retain(|row, fold| seen.contains(row) || fold.glide.is_running(now, motion));
    }

    fn settle(
        glide: &mut Glide,
        target: f32,
        time: (Instant, Motion),
    ) {
        let (now, motion) = time;
        if motion.is_reduced() {
            glide.snap(target);
        }
        glide.go_to(target, now, motion);
    }

    pub(crate) fn closing(
        &self,
        now: Instant,
        motion: Motion,
    ) -> HashSet<RowId> {
        self.rows
            .iter()
            .filter(|(_, fold)| fold.glide.target() < 1.0 && fold.glide.is_running(now, motion))
            .map(|(row, _)| row.clone())
            .collect()
    }

    pub(crate) fn running(
        &self,
        time: (Instant, Motion),
    ) -> impl Iterator<Item = (&RowId, usize, f32)> {
        let (now, motion) = time;
        self.rows
            .iter()
            .filter(move |(_, fold)| fold.glide.is_running(now, motion))
            .map(move |(row, fold)| (row, fold.at, fold.glide.value(now, motion)))
    }

    pub(crate) fn moves(
        &self,
        row: &RowId,
        at: (Instant, Motion),
    ) -> bool {
        let (now, motion) = at;
        let fold = self.rows.get(row);
        fold.is_some_and(|fold| fold.glide.is_running(now, motion))
    }

    pub(crate) fn is_moving(
        &self,
        at: (Instant, Motion),
    ) -> bool {
        let (now, motion) = at;
        self.rows
            .values()
            .any(|fold| fold.glide.is_running(now, motion))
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
        folds.share(&row, (Expansion::Expanded, 0), after(start, 0));
        folds.share(&row, (Expansion::Collapsed, 0), after(start, 0));
        let (now, motion) = after(start, 90);
        let share = folds.share(&row, (Expansion::Collapsed, 0), (now, motion));
        assert!(share > 0.0 && share < 1.0, "{share}");
        assert!(folds.closing(now, motion).contains(&row), "held");
        let (now, motion) = after(start, 180);
        let share = folds.share(&row, (Expansion::Collapsed, 0), (now, motion));
        assert_eq!(share, 0.0);
        assert!(!folds.closing(now, motion).contains(&row), "released");
    }

    #[test]
    fn a_first_sighting_is_already_at_rest() {
        let cases = [(Expansion::Expanded, 1.0), (Expansion::Collapsed, 0.0)];
        for (expansion, wanted) in cases {
            let (mut folds, row) = (Folds::default(), RowId::from("repo"));
            let at = after(Instant::now(), 0);
            assert_eq!(
                folds.share(&row, (expansion, 0), at),
                wanted,
                "{expansion:?}"
            );
            assert!(!folds.moves(&row, at) && !folds.is_moving(at), "at rest");
        }
    }

    #[gpui::test]
    fn a_deleted_row_leaves_no_fold_behind(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let folder = RowId::from("folder");
        let remembered = |cx: &mut gpui::VisualTestContext| {
            sidebar.read_with(cx, |this, _| this.lists.folds.rows.contains_key(&folder))
        };
        assert!(remembered(cx), "a drawn parent");
        sidebar.update(cx, |this, cx| {
            this.send(Command::CommitRemoval(folder.clone()), cx);
        });
        cx.run_until_parked();
        assert!(!remembered(cx), "pruned with its row");
    }

    #[test]
    fn only_the_rows_built_this_frame_keep_a_resting_fold() {
        let (mut folds, start) = (Folds::default(), Instant::now());
        let (seen, scrolled_off, gliding) = ("seen", "scrolled-off", "gliding");
        let at = after(start, 0);
        for row in [seen, scrolled_off, gliding] {
            folds.share(&RowId::from(row), (Expansion::Expanded, 0), at);
        }
        folds.share(&RowId::from(gliding), (Expansion::Collapsed, 0), at);
        folds.keep_seen(&HashSet::from([RowId::from(seen)]), at);
        let kept: HashSet<&str> = folds.rows.keys().map(RowId::as_str).collect();
        assert_eq!(kept, HashSet::from([seen, gliding]), "a glide runs on");
        folds.keep_seen(&HashSet::new(), after(start, 180));
        assert!(folds.rows.is_empty(), "nothing left once it has landed");
    }

    #[test]
    fn a_toggled_fold_starts_its_glide_without_being_built() {
        let (mut folds, row, start) = (Folds::default(), RowId::from("repo"), Instant::now());
        folds.share(&row, (Expansion::Expanded, 7), after(start, 0));
        folds.retarget(|_| Some(Expansion::Collapsed), after(start, 0));
        let (now, motion) = after(start, 90);
        let running: Vec<_> = folds.running((now, motion)).collect();
        assert_eq!(running.len(), 1, "gliding");
        assert_eq!(
            (running[0].0, running[0].1),
            (&row, 7),
            "where it was built"
        );
        assert!(running[0].2 > 0.0 && running[0].2 < 1.0, "{}", running[0].2);
        assert!(
            folds.closing(now, motion).contains(&row),
            "held while closing"
        );
    }

    #[test]
    fn reduced_motion_folds_at_once() {
        let (mut folds, row) = (Folds::default(), RowId::from("repo"));
        let at = (Instant::now(), Motion::reduced());
        folds.share(&row, (Expansion::Expanded, 0), at);
        assert_eq!(folds.share(&row, (Expansion::Collapsed, 0), at), 0.0);
        assert!(!folds.is_moving(at) && folds.closing(at.0, at.1).is_empty());
    }
}
