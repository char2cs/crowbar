use std::time::{Duration, Instant};

use sidebar::{Project, ProjectId, SlideDirection};
use ui::{Glide, Motion};

use crate::sidebar::geometry::scale::ZEN_SLIDE;

const SPAN: Duration = Duration::from_millis(300);

#[derive(Debug)]
pub(crate) struct SlideRun {
    pub(crate) from: ProjectId,
    pub(crate) to: ProjectId,
    direction: SlideDirection,
    glide: Glide,
}

impl SlideRun {
    pub(super) fn between(
        ends: (ProjectId, ProjectId),
        projects: &[Project],
        at: (Instant, Motion),
    ) -> Option<Self> {
        let index = |id: &ProjectId| projects.iter().position(|project| &project.id == id);
        let direction = SlideDirection::between(index(&ends.0)?, index(&ends.1)?, projects.len());
        let mut run = Self::held(ends, direction, 0.0);
        run.glide_to(1.0, at);
        Some(run)
    }

    pub(super) fn held(
        (from, to): (ProjectId, ProjectId),
        direction: SlideDirection,
        progress: f32,
    ) -> Self {
        let glide = Glide::resting(progress, SPAN, ZEN_SLIDE);
        Self {
            from,
            to,
            direction,
            glide,
        }
    }

    pub(super) fn glide_to(
        &mut self,
        target: f32,
        (now, motion): (Instant, Motion),
    ) {
        self.glide.go_to(target, now, motion);
    }

    pub(super) fn is_over(
        &self,
        at: (Instant, Motion),
    ) -> bool {
        let target = self.glide.target();
        !self.is_moving(at) && (target <= 0.0 || target >= 1.0)
    }

    pub(super) fn is_moving(
        &self,
        (now, motion): (Instant, Motion),
    ) -> bool {
        self.glide.is_running(now, motion)
    }

    pub(super) fn progress(
        &self,
        (now, motion): (Instant, Motion),
    ) -> f32 {
        self.glide.value(now, motion)
    }

    pub(super) fn places(
        &self,
        at: (Instant, Motion),
    ) -> [(ProjectId, f32); 2] {
        let (progress, sign) = (self.progress(at), self.direction.sign());
        [
            (self.from.clone(), -sign * progress),
            (self.to.clone(), sign * (1.0 - progress)),
        ]
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{DemoShell, SpaceList as _};

    use super::*;

    #[test]
    fn the_two_spaces_stay_one_width_apart_on_the_slides_side() {
        let projects = DemoShell::rich().projects();
        let at = (Instant::now(), Motion::default());
        let cases = [("website", 1.0), ("api", -1.0)];
        for (to, side) in cases {
            let ends = (ProjectId::from("inv"), ProjectId::from(to));
            let run = SlideRun::between(ends, &projects, at).expect("both listed");
            let shares = run.places(at).map(|(_, share)| share);
            assert_eq!(shares, [0.0, side], "{to}");
        }
    }
}
