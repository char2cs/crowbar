use std::collections::BTreeMap;
use std::time::Instant;

use layout::{DrawnPoint, IdeDrawn, IdeStop, Rect};
use protocol::PaneId;
use ui::Motion;

use crate::host::pane::pane_hole::PaneHole;
use crate::layout_view::swipe::ide::ide_geometry::IdeGeometry;
use crate::layout_view::swipe::ide::ide_ghost::IdeGhost;
use crate::layout_view::swipe::ide::ide_glide::IdeGlide;
use crate::layout_view::swipe::ide::ide_stage::IdeStage;

#[derive(Debug, Default)]
pub(crate) struct IdeStages {
    stages: BTreeMap<PaneId, IdeStage>,
    ghosts: BTreeMap<PaneId, IdeGhost>,
    pub(crate) announced: Option<Vec<PaneHole>>,
}

impl IdeStages {
    pub(crate) fn get(
        &self,
        group: &PaneId,
    ) -> Option<&IdeStage> {
        self.stages.get(group)
    }

    pub(crate) fn ghost(
        &self,
        group: &PaneId,
    ) -> Option<Rect> {
        self.ghosts.get(group).map(IdeGhost::at)
    }

    pub(crate) fn is_running(&self) -> bool {
        let gliding = |stage: &IdeStage| matches!(stage, IdeStage::Gliding(_));
        !self.ghosts.is_empty() || self.stages.values().any(gliding)
    }

    pub(crate) fn is_still(&self) -> bool {
        self.stages.is_empty() && self.ghosts.is_empty()
    }

    pub(crate) fn follow(
        &mut self,
        group: &PaneId,
        (was, geometry): (IdeStop, &IdeGeometry),
        clock: (Instant, Motion),
    ) {
        let from = match self.stages.get(group) {
            Some(IdeStage::Gliding(glide)) if !glide.arrives_at(geometry.stop) => {
                glide.drawn(geometry)
            },
            None if was != geometry.stop => rested(was, geometry),
            Some(_) | None => return,
        };
        self.glide(group, (from, 0.0), (geometry, clock));
    }

    pub(crate) fn hold(
        &mut self,
        group: &PaneId,
        (drawn, geometry): (IdeDrawn, &IdeGeometry),
        clock: (Instant, Motion),
    ) -> bool {
        let held = IdeStage::Held(drawn);
        let previous = self.stages.get(group).copied();
        if previous == Some(held) {
            return false;
        }
        self.leave(group, (previous, drawn), (geometry, clock));
        self.stages.insert(group.clone(), held);
        true
    }

    pub(crate) fn release(
        &mut self,
        group: &PaneId,
        velocity: f32,
        (geometry, clock): (&IdeGeometry, (Instant, Motion)),
    ) -> bool {
        let Some(IdeStage::Held(drawn)) = self.stages.get(group).copied() else {
            return false;
        };
        self.glide(group, (drawn, velocity), (geometry, clock));
        true
    }

    pub(crate) fn step(
        &mut self,
        (now, motion): (Instant, Motion),
    ) {
        self.stages.retain(|_, stage| match stage {
            IdeStage::Held(_) => true,
            IdeStage::Gliding(glide) => glide.step(now),
        });
        self.ghosts.retain(|_, ghost| ghost.step((now, motion)));
    }

    pub(crate) fn retain(
        &mut self,
        groups: &[PaneId],
    ) {
        self.stages.retain(|group, _| groups.contains(group));
        self.ghosts.retain(|group, _| groups.contains(group));
    }

    fn glide(
        &mut self,
        group: &PaneId,
        release: (IdeDrawn, f32),
        (geometry, clock): (&IdeGeometry, (Instant, Motion)),
    ) {
        match IdeGlide::released(release, geometry, clock) {
            Some(glide) => self.stages.insert(group.clone(), IdeStage::Gliding(glide)),
            None => self.stages.remove(group),
        };
    }

    fn leave(
        &mut self,
        group: &PaneId,
        change: (Option<IdeStage>, IdeDrawn),
        (geometry, clock): (&IdeGeometry, (Instant, Motion)),
    ) {
        let (previous, next) = change;
        let Some((IdeStage::Gliding(glide), old)) = previous.zip(next.leaving) else {
            return;
        };
        if glide.heading() != IdeStop::Closed(old) {
            return;
        }
        let from = glide.drawn(geometry).frame.card;
        let to = geometry.frame(IdeStop::Closed(old)).card;
        if let Some(ghost) = IdeGhost::leaving((from, to), clock) {
            self.ghosts.insert(group.clone(), ghost);
        }
    }
}

fn rested(
    was: IdeStop,
    geometry: &IdeGeometry,
) -> IdeDrawn {
    let from = match was {
        IdeStop::Closed(_) => IdeStop::Closed(geometry.edge),
        IdeStop::Dock(_) | IdeStop::Full => was,
    };
    let point = DrawnPoint {
        from,
        to: geometry.stop,
        k: 0.0,
    };
    IdeDrawn {
        frame: geometry.frame(from),
        point: Some(point),
        leaving: None,
    }
}

#[cfg(test)]
mod tests {
    use layout::Edge;

    use super::*;
    use crate::test_support::pane_id;

    fn geometry(stop: IdeStop) -> IdeGeometry {
        let area = Rect {
            x: 0.0,
            y: 0.0,
            width: 1000.0,
            height: 700.0,
        };
        IdeGeometry {
            area,
            share: 0.5,
            edge: Edge::Left,
            stop,
        }
    }

    #[test]
    fn a_new_stop_glides_from_where_the_card_is_unless_it_is_held() {
        use IdeStop::{Closed, Dock, Full};
        let clock = (Instant::now(), Motion::default());
        let left = Dock(Edge::Left);
        let cases = [
            (
                "opening from its edge",
                Closed(Edge::Right),
                left,
                Closed(Edge::Left),
            ),
            ("spreading", left, Full, left),
        ];
        let group = pane_id("a");
        for (name, was, now, from) in cases {
            let mut stages = IdeStages::default();
            let at = geometry(now);
            stages.follow(&group, (was, &at), clock);
            let drawn = stages.get(&group).expect(name).drawn(&at);
            assert!(drawn.frame.looks_like(&at.frame(from)), "{name}");
            let back = geometry(was);
            stages.follow(&group, (now, &back), clock);
            let turned = stages.get(&group).map(|stage| stage.drawn(&back).frame);
            assert!(
                turned.is_none_or(|frame| frame.looks_like(&drawn.frame)),
                "{name}: no jump"
            );
            stages.hold(&group, (drawn, &at), clock);
            stages.follow(&group, (was, &back), clock);
            assert_eq!(stages.get(&group), Some(&IdeStage::Held(drawn)), "{name}");
            stages.retain(&[]);
            assert!(stages.is_still(), "{name}");
        }
    }

    #[test]
    fn holding_the_same_frame_again_and_releasing_nothing_change_nothing() {
        let clock = (Instant::now(), Motion::default());
        let (group, at) = (pane_id("a"), geometry(IdeStop::Full));
        let mut stages = IdeStages::default();
        assert!(!stages.release(&group, 1.0, (&at, clock)), "nothing held");
        let drawn = rested(IdeStop::Closed(Edge::Left), &at);
        let cases = [true, false, false];
        for changed in cases {
            assert_eq!(stages.hold(&group, (drawn, &at), clock), changed);
        }
        assert!(!stages.is_running(), "a held card waits for the fingers");
        assert!(stages.release(&group, 1.0, (&at, clock)));
        assert!(stages.is_running());
    }
}
