use std::time::{Duration, Instant};

use sidebar::{Project, ProjectId, SlideDirection};
use ui::{Glide, Motion};

use crate::sidebar::scale::ZEN_SLIDE;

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
        let ((from, to), (now, motion)) = (ends, at);
        let index = |id: &ProjectId| projects.iter().position(|project| &project.id == id);
        let direction = SlideDirection::between(index(&from)?, index(&to)?, projects.len());
        let mut glide = Glide::resting(0.0, SPAN, ZEN_SLIDE);
        glide.go_to(1.0, now, motion);
        Some(Self {
            from,
            to,
            direction,
            glide,
        })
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
