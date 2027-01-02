use std::cell::RefCell;
use std::rc::Rc;
use std::time::Duration;

use gpui::{
    App, AppContext as _, Bounds, Context, Edges, Entity, Modifiers, Pixels, Point, TestAppContext,
    TouchEvent, TouchId, TouchPhase, VisualTestContext, Window, WindowBounds, WindowOptions, px,
    size,
};
use sheet::GlassButton;
use sidebar::{Host, HostId, HostKind, HostState};
use stage::{Page, Scene, Stage};
use ui::{Theme, Vibrancy};

use crate::page::filling::Filling;
use crate::page::header::Header;
use crate::page::header::title::Title;
use crate::page::header::words::Words;
use crate::rail::rail_hosts::RailHosts;
use crate::stage_view::StageView;
use crate::stage_view::stage_event::StageEvent;
use crate::stage_view::stage_parts::StageParts;
use crate::test_support::faces::Faces;

const HEIGHT: Pixels = px(874.0);
const SETTLED: Duration = Duration::from_secs(5);

pub(crate) struct Opened {
    pub(crate) view: Entity<StageView>,
    pub(crate) window: VisualTestContext,
    heard: Rc<RefCell<Vec<StageEvent>>>,
}

pub(crate) fn host(id: &str) -> Host {
    Host {
        id: HostId::from(id),
        name: id.into(),
        kind: HostKind::Remote,
        state: HostState::Up,
        endpoint: None,
    }
}

pub(crate) fn named(name: &'static str) -> Filling {
    let title = Title::Words(Words {
        name: name.into(),
        ..Words::default()
    });
    let header = Header {
        title,
        buttons: Vec::new(),
    };
    Filling {
        header: Some(header),
        ..Filling::default()
    }
}

fn furnish(
    view: &mut StageView,
    cx: &mut Context<'_, StageView>,
) {
    view.fill(Page::Threads, named("Home"), cx);
    view.fill(Page::Thread, named("A thread"), cx);
    view.fill(Page::Code, named("Code"), cx);
    view.fill(Page::Files, named("Files"), cx);
    let hosts = RailHosts {
        hosts: vec![host("studio"), host("laptop")],
        chosen: Some(HostId::from("laptop")),
    };
    view.show_hosts(hosts, cx);
}

pub(crate) fn open(
    cx: &mut TestAppContext,
    place: (Page, Pixels),
) -> Opened {
    open_between(cx, place, Edges::default())
}

pub(crate) fn between(
    left: f32,
    right: f32,
) -> Edges<Pixels> {
    Edges {
        left: px(left),
        right: px(right),
        ..Edges::default()
    }
}

pub(crate) fn open_between(
    cx: &mut TestAppContext,
    (page, width): (Page, Pixels),
    safe: Edges<Pixels>,
) -> Opened {
    cx.update(|cx| {
        ui::init(cx).expect("the design system");
        Theme::app(cx).with_vibrancy(Vibrancy::Veiled).install(cx);
    });
    let parts = StageParts {
        page,
        level: 0,
        faces: Rc::new(Faces::default()),
        safe_area: Rc::new(move |_| safe),
    };
    let bounds = Bounds::new(Point::default(), size(width, HEIGHT));
    let sized = WindowOptions {
        window_bounds: Some(WindowBounds::Windowed(bounds)),
        ..WindowOptions::default()
    };
    let window = cx.update(|cx| {
        let stage =
            |window: &mut Window, cx: &mut App| cx.new(|cx| StageView::new(parts, window, cx));
        cx.open_window(sized, stage).expect("a window")
    });
    let view = window.root(cx).unwrap();
    let mut window = VisualTestContext::from_window(window.into(), cx);
    let heard = Rc::new(RefCell::new(Vec::new()));
    let hearing = Rc::clone(&heard);
    window.update(|_, cx| {
        let hear = move |_, event: &StageEvent, _: &mut _| hearing.borrow_mut().push(event.clone());
        cx.subscribe(&view, hear).detach();
    });
    let mut opened = Opened {
        view,
        window,
        heard,
    };
    opened.change(|view, _, cx| furnish(view, cx));
    opened
}

impl Opened {
    pub(crate) fn change(
        &mut self,
        change: impl FnOnce(&mut StageView, &mut Window, &mut Context<'_, StageView>),
    ) {
        self.window.update(|window, cx| {
            self.view.update(cx, |view, cx| change(view, window, cx));
        });
        self.window.run_until_parked();
    }

    pub(crate) fn settle(
        &mut self,
        change: impl FnOnce(&mut StageView, &mut Window, &mut Context<'_, StageView>),
    ) {
        self.change(change);
        self.wait(Duration::from_secs(5));
    }

    pub(crate) fn draw(&mut self) {
        self.window.update(|window, _| window.refresh());
        self.window.run_until_parked();
    }

    pub(crate) fn wait(
        &mut self,
        time: Duration,
    ) {
        self.window.executor().advance_clock(time);
        self.draw();
    }

    pub(crate) fn bounds(
        &mut self,
        selector: &'static str,
    ) -> Bounds<Pixels> {
        self.window.debug_bounds(selector).expect(selector)
    }

    pub(crate) fn host_at(
        &mut self,
        at: Point<Pixels>,
    ) -> Option<(HostId, Bounds<Pixels>)> {
        self.view
            .read_with(&self.window, |view, _| view.host_at(at))
    }

    pub(crate) fn press(
        &mut self,
        selector: &'static str,
    ) {
        let at = self.bounds(selector).center();
        self.window.simulate_click(at, Modifiers::none());
        self.wait(SETTLED);
    }

    pub(crate) fn hold(
        &mut self,
        selector: &'static str,
        time: Duration,
    ) {
        let position = self.bounds(selector).center();
        let touch = |phase| TouchEvent {
            id: TouchId(1),
            phase,
            position,
            ..TouchEvent::default()
        };
        self.window.simulate_event(touch(TouchPhase::Started));
        self.wait(time);
        self.window.simulate_event(touch(TouchPhase::Ended));
        self.wait(SETTLED);
    }

    pub(crate) fn glass(&mut self) -> Vec<GlassButton> {
        let view = self.view.clone();
        let glass = |window: &mut Window, cx: &mut App| view.read(cx).header_buttons(window, cx);
        self.window.update(glass)
    }

    pub(crate) fn press_glass(
        &mut self,
        id: &str,
    ) {
        self.settle(|view, window, cx| view.press(id, window, cx));
    }

    pub(crate) fn stage(&mut self) -> Stage {
        self.view.read_with(&self.window, |view, _| *view.stage())
    }

    pub(crate) fn scene(&mut self) -> Scene {
        let view = self.view.clone();
        let scene = |window: &mut Window, cx: &mut App| view.read(cx).scene(window, cx);
        self.window.update(scene)
    }

    pub(crate) fn heard(&self) -> Vec<StageEvent> {
        self.heard.take()
    }
}
