mod slide_run;
mod sliding;
mod space_blend;

pub use space_blend::SpaceBlend;

use std::time::Instant;

use sidebar::{Project, ProjectId};
use ui::Motion;

use crate::column::space_slide::slide_run::SlideRun;

#[derive(Debug, Default)]
pub(crate) struct SpaceSlide {
    drawn: Option<ProjectId>,
    expected: Option<ProjectId>,
    run: Option<SlideRun>,
}

impl SpaceSlide {
    pub(crate) fn snap_to(
        &mut self,
        project: ProjectId,
    ) {
        self.run = None;
        self.expected = Some(project);
    }

    fn follow(
        &mut self,
        active: Option<ProjectId>,
        projects: impl FnOnce() -> Vec<Project>,
        at: (Instant, Motion),
    ) {
        if active == self.drawn {
            return;
        }
        let from = std::mem::replace(&mut self.drawn, active);
        let expected = self.expected.take();
        if expected.is_some() && expected == self.drawn {
            return;
        }
        let ends = from.zip(self.drawn.clone());
        let ends = ends.filter(|_| !at.1.is_reduced());
        self.run = ends.and_then(|ends| SlideRun::between(ends, &projects(), at));
    }

    fn running(
        &self,
        at: (Instant, Motion),
    ) -> Option<&SlideRun> {
        self.run.as_ref().filter(|run| run.is_moving(at))
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{DemoShell, SpaceList as _};

    use super::*;

    type Case = (&'static str, Option<&'static str>, &'static str, bool);

    const CASES: &[Case] = &[
        ("a listed space", None, "website", true),
        (
            "the one a pick announced",
            Some("website"),
            "website",
            false,
        ),
        ("another than announced", Some("api"), "website", true),
        ("one the host does not list", None, "elsewhere", false),
    ];

    fn announce(
        slide: &mut SpaceSlide,
        space: Option<&str>,
    ) {
        if let Some(space) = space {
            slide.snap_to(space.into());
        }
    }

    #[test]
    fn a_change_of_space_slides_unless_it_was_announced() {
        let at = (Instant::now(), Motion::default());
        let projects = || DemoShell::rich().projects();
        for &(name, announced, to, slides) in CASES {
            let mut slide = SpaceSlide::default();
            slide.follow(Some("inv".into()), projects, at);
            assert!(slide.running(at).is_none(), "{name}: the first sighting");
            announce(&mut slide, announced);
            slide.follow(Some(to.into()), projects, at);
            assert_eq!(slide.running(at).is_some(), slides, "{name}");
        }
    }
}
