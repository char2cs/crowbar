pub(crate) mod draw;
mod dress;
mod filled;
mod furnish;
pub(crate) mod moves;
pub(crate) mod stage_event;

use std::collections::BTreeMap;
use std::rc::Rc;

use backdrop::Backdrop;
use gpui::{AppContext as _, Context, Entity, EventEmitter, Pixels, SharedString, Window};
use gradient::SpaceTheme;
use stage::{Page, Stage};

use crate::rail::rail_button::RailButton;
use crate::rail::rail_faces::RailFaces;
use crate::rail::rail_hosts::RailHosts;
use crate::stage_view::draw::cover::Cover;
use crate::stage_view::filled::Filled;
use crate::stage_view::stage_event::StageEvent;

pub struct StageView {
    stage: Stage,
    slots: BTreeMap<Page, Filled>,
    faces: Rc<dyn RailFaces>,
    hosts: RailHosts,
    buttons: Vec<RailButton>,
    cover: Option<Rc<dyn Cover>>,
    notice: Option<SharedString>,
    theme: SpaceTheme,
    ground: Entity<Backdrop>,
    blend: Option<([SpaceTheme; 2], f32)>,
    keyboard: Pixels,
}

impl EventEmitter<StageEvent> for StageView {}

impl std::fmt::Debug for StageView {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("StageView")
            .field("stage", &self.stage)
            .field("hosts", &self.hosts)
            .finish_non_exhaustive()
    }
}

impl StageView {
    pub fn new(
        stage: Stage,
        faces: Rc<dyn RailFaces>,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        let mut view = Self {
            stage,
            slots: BTreeMap::new(),
            faces,
            hosts: RailHosts::default(),
            buttons: Vec::new(),
            cover: None,
            notice: None,
            theme: SpaceTheme::default(),
            ground: cx.new(|_| Backdrop::default()),
            blend: None,
            keyboard: Pixels::ZERO,
        };
        view.wear(SpaceTheme::default(), window, cx);
        view
    }

    #[must_use]
    pub fn stage(&self) -> &Stage {
        &self.stage
    }

    #[must_use]
    pub fn hosts(&self) -> &RailHosts {
        &self.hosts
    }

    pub(crate) fn rail_buttons(&self) -> &[RailButton] {
        &self.buttons
    }

    pub(crate) fn faces(&self) -> &dyn RailFaces {
        &*self.faces
    }

    pub(crate) fn slots(&self) -> &BTreeMap<Page, Filled> {
        &self.slots
    }

    pub(crate) fn shown_cover(&self) -> Option<Rc<dyn Cover>> {
        self.cover.clone()
    }

    pub(crate) fn is_covered(&self) -> bool {
        self.cover.is_some()
    }

    pub(crate) fn keyboard(&self) -> Pixels {
        self.keyboard
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use super::*;
    use crate::test_support::faces::Faces;

    #[gpui::test]
    fn a_new_stage_stands_where_it_was_left_and_knows_no_host(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("the design system"));
        for (page, level) in [(Page::Threads, 2), (Page::Code, 0)] {
            let stage = Stage::resting(page, level, f32::from(px(402.0)));
            let faces = Rc::new(Faces::default());
            let (view, cx) =
                cx.add_window_view(|window, cx| StageView::new(stage, faces, window, cx));
            let (stage, hosts) = view.read_with(cx, |view, _| (view.stage, view.hosts.clone()));
            assert_eq!((stage.opened(), stage.level()), (page, level));
            assert_eq!(hosts, RailHosts::default());
        }
    }
}
