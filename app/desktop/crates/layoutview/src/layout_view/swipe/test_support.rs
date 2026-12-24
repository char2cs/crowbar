use std::cell::{Cell, RefCell};
use std::rc::Rc;
use std::time::{Duration, Instant};

use gpui::{App, Entity, TestAppContext, VisualTestContext, point, px};
use layout::{
    Claim, Command, Edge, EditorView, FingerTrail, Guard, IdeDrawn, IdeSwipe, Layout, Rect, Settled,
};

use crate::host::layout_event::LayoutEvent;
use crate::host::pane::pane_hole::PaneHole;
use crate::layout_view::LayoutView;
use crate::layout_view::swipe::ide::ide_rest::IdeRest;
use crate::layout_view::swipe::swipe_target::SwipeTarget;
use crate::test_support::{FakeSource, Harness, layout_of, open_tab, open_with, pane_id};

pub(super) const FRAME: Duration = Duration::from_millis(16);

pub(super) const FRAMES_TO_REST: usize = 60;

pub(super) struct Stage<'a> {
    pub(super) view: Entity<LayoutView>,
    pub(super) cx: &'a mut VisualTestContext,
    pub(super) clock: Rc<Cell<Instant>>,
    pub(super) layout: Layout,
    pub(super) framed: Rc<RefCell<usize>>,
}

pub(super) fn with_ide(view: EditorView) -> Layout {
    let mut layout = layout_of("a", &[]);
    open_tab(&mut layout, "t1");
    set_view(&mut layout, view);
    layout
}

pub(super) fn set_view(
    layout: &mut Layout,
    view: EditorView,
) {
    let command = Command::SetEditorView {
        pane: pane_id("a"),
        view,
    };
    layout.apply(command).expect("a view");
}

pub(super) fn staged(
    cx: &mut TestAppContext,
    layout: Layout,
    source: FakeSource,
) -> Stage<'_> {
    let Harness {
        view, cx, clock, ..
    } = open_with(cx, &layout, source);
    let framed = counted(&view, cx);
    Stage {
        view,
        cx,
        clock,
        layout,
        framed,
    }
}

pub(super) fn counted(
    view: &Entity<LayoutView>,
    cx: &mut VisualTestContext,
) -> Rc<RefCell<usize>> {
    let framed = Rc::new(RefCell::new(0));
    let count = Rc::clone(&framed);
    let seen = move |_, event: &LayoutEvent, _: &mut App| {
        *count.borrow_mut() += usize::from(*event == LayoutEvent::Framed);
    };
    cx.update(|_, cx| cx.subscribe(view, seen).detach());
    framed
}

pub(super) fn stage(
    cx: &mut TestAppContext,
    view: EditorView,
) -> Stage<'_> {
    staged(cx, with_ide(view), FakeSource::starting_at_first_tab())
}

impl Stage<'_> {
    pub(super) fn apply(
        &mut self,
        view: EditorView,
    ) {
        set_view(&mut self.layout, view);
        self.show();
    }

    pub(super) fn show(&mut self) {
        let tab = self.layout.showing("").cloned();
        self.view.update(self.cx, |view, cx| view.set_tab(tab, cx));
        self.cx.run_until_parked();
    }

    pub(super) fn after(
        &mut self,
        time: Duration,
    ) {
        self.clock.set(self.clock.get() + time);
        self.cx.update(|window, _| window.refresh());
        self.cx.run_until_parked();
    }

    pub(super) fn rest(&mut self) {
        (0..FRAMES_TO_REST).for_each(|_| self.after(FRAME));
    }

    pub(super) fn left_of(
        &mut self,
        part: &'static str,
    ) -> Option<f32> {
        self.cx.debug_bounds(part).map(|at| f32::from(at.left()))
    }

    pub(super) fn card(&mut self) -> f32 {
        self.left_of("ide-card").expect("a card")
    }

    pub(super) fn content(&mut self) -> Rect {
        self.view.read_with(self.cx, |view, _| view.local())
    }

    pub(super) fn hole(
        &mut self,
        name: &str,
    ) -> Option<PaneHole> {
        let content = self.content();
        let holes = self.view.read_with(self.cx, |view, _| view.holes(content));
        holes.into_iter().find(|hole| hole.pane == pane_id(name))
    }

    pub(super) fn target(
        &mut self,
        (x, y): (f32, f32),
    ) -> Option<SwipeTarget> {
        let at = point(px(x), px(y));
        self.view
            .read_with(self.cx, |view, _| view.swipe_target(at))
    }

    pub(super) fn rest_of(&mut self) -> IdeRest {
        let rest = self
            .view
            .read_with(self.cx, |view, _| view.ide_rest(&pane_id("a")));
        rest.expect("a chat pane")
    }

    pub(super) fn swipe(
        &mut self,
        toward: Edge,
        travelled: f32,
    ) -> IdeSwipe {
        let rest = self.rest_of();
        let mut travel = FingerTrail::default();
        travel.advance(travelled, 1.0);
        let claim = Claim {
            axis: toward.axis(),
            toward,
            guard: Guard::Free,
            travel,
            lifted: None,
        };
        IdeSwipe::begin(claim, rest.from, rest.area, rest.share)
    }

    pub(super) fn hold(
        &mut self,
        swipe: &IdeSwipe,
    ) {
        let drawn = swipe.drawn();
        self.view
            .update(self.cx, |view, cx| view.hold_ide(&pane_id("a"), drawn, cx));
        self.cx.run_until_parked();
    }

    pub(super) fn release(
        &mut self,
        velocity: f32,
    ) {
        let settled = Settled {
            form: self.rest_of().from,
            edge: Edge::Right,
            velocity,
        };
        let (view, chat) = (self.view.clone(), pane_id("a"));
        view.update(self.cx, |view, cx| view.release_ide(&chat, settled, cx));
        self.cx.run_until_parked();
    }

    pub(super) fn caught(&mut self) -> Option<IdeDrawn> {
        self.view
            .read_with(self.cx, |view, _| view.catch_ide(&pane_id("a")))
    }
}
