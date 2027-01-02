pub(crate) mod draw;
mod dress;
mod filled;
mod furnish;
pub(crate) mod moves;
pub(crate) mod stage_event;
pub(crate) mod stage_parts;

use std::collections::BTreeMap;
use std::rc::Rc;

use backdrop::Backdrop;
use gpui::{App, AppContext as _, Bounds, Context, Edges, Entity, EventEmitter, Pixels, Window};
use gradient::SpaceTheme;
use stage::{Page, Stage};

use crate::rail::host_frames::HostFrames;
use crate::rail::rail_button::RailButton;
use crate::rail::rail_faces::RailFaces;
use crate::rail::rail_hosts::RailHosts;
use crate::stage_view::draw::cover::Cover;
use crate::stage_view::filled::Filled;
use crate::stage_view::moves::room::room;
use crate::stage_view::moves::safe_area::SafeArea;
use crate::stage_view::stage_event::StageEvent;
use crate::stage_view::stage_parts::StageParts;

type WaitingRoom = Rc<dyn Fn(Bounds<Pixels>, &mut App)>;

pub struct StageView {
    stage: Stage,
    safe_area: SafeArea,
    slots: BTreeMap<Page, Filled>,
    faces: Rc<dyn RailFaces>,
    hosts: RailHosts,
    host_frames: HostFrames,
    buttons: Vec<RailButton>,
    cover: Option<Rc<dyn Cover>>,
    theme: SpaceTheme,
    ground: Entity<Backdrop>,
    blend: Option<([SpaceTheme; 2], f32)>,
    keyboard: Pixels,
    pub(crate) waiting: Option<WaitingRoom>,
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
        parts: StageParts,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        let room = room((parts.safe_area)(window), window);
        let mut view = Self {
            stage: Stage::resting(parts.page, parts.level, room),
            safe_area: parts.safe_area,
            slots: BTreeMap::new(),
            faces: parts.faces,
            hosts: RailHosts::default(),
            host_frames: HostFrames::default(),
            buttons: Vec::new(),
            cover: None,
            theme: SpaceTheme::default(),
            ground: cx.new(|_| Backdrop::default()),
            blend: None,
            keyboard: Pixels::ZERO,
            waiting: None,
        };
        view.wear(SpaceTheme::default(), window, cx);
        view
    }

    #[must_use]
    pub fn stage(&self) -> &Stage {
        &self.stage
    }

    #[must_use]
    pub fn safe_area(
        &self,
        window: &Window,
    ) -> Edges<Pixels> {
        (self.safe_area)(window)
    }

    #[must_use]
    pub fn hosts(&self) -> &RailHosts {
        &self.hosts
    }

    pub(crate) fn host_frames(&self) -> &HostFrames {
        &self.host_frames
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

    #[must_use]
    pub fn is_covered(&self) -> bool {
        self.cover.is_some()
    }

    #[must_use]
    pub fn keyboard(&self) -> Pixels {
        self.keyboard
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::faces::Faces;

    fn standing(
        page: Page,
        level: u16,
    ) -> StageParts {
        StageParts {
            page,
            level,
            faces: Rc::new(Faces::default()),
            safe_area: Rc::new(|_| Edges::default()),
        }
    }

    #[gpui::test]
    fn a_new_stage_stands_where_it_was_left_and_knows_no_host(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("the design system"));
        for (page, level) in [(Page::Threads, 2), (Page::Code, 0)] {
            let parts = standing(page, level);
            let (view, cx) = cx.add_window_view(|window, cx| StageView::new(parts, window, cx));
            let (stage, hosts) = view.read_with(cx, |view, _| (view.stage, view.hosts.clone()));
            assert_eq!((stage.opened(), stage.level()), (page, level));
            assert_eq!(hosts, RailHosts::default());
        }
    }
}
