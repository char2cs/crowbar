use std::rc::Rc;

use gpui::{
    AnyView, AnyWindowHandle, App, AppContext as _, Entity, TestAppContext, VisualTestContext, px,
    size,
};

use crate::test_support::Recorder;
use crate::test_support::fixture::blank::Blank;
use sidebar::{DemoShell, Preferences, Scope};

use crate::sidebar::{Clock, Sidebar, Wiring};

fn executor_clock(cx: &App) -> Rc<dyn Clock> {
    let executor = cx.background_executor().clone();
    Rc::new(move || executor.now())
}

pub(crate) fn open(
    cx: &mut TestAppContext,
    data: DemoShell,
) -> (Rc<Recorder>, Entity<Sidebar>, &mut VisualTestContext) {
    open_over(cx, data, |cx| cx.new(|_| Blank::default()).into())
}

pub(crate) fn open_over(
    cx: &mut TestAppContext,
    data: DemoShell,
    content: fn(&mut App) -> AnyView,
) -> (Rc<Recorder>, Entity<Sidebar>, &mut VisualTestContext) {
    cx.update(|cx| ui::init(cx).expect("ui installs"));
    let recorder = Rc::new(Recorder::new(data));
    let shared = Rc::clone(&recorder);
    let (sidebar, cx) = cx.add_window_view(move |_, cx| {
        let content = content(cx);
        let clock = executor_clock(cx);
        let wiring: Wiring = (Rc::clone(&shared) as _, shared, content);
        Sidebar::new(wiring, (Scope::Window, Preferences::default(), clock, cx))
    });
    cx.simulate_resize(size(px(1200.0), px(800.0)));
    cx.run_until_parked();
    (recorder, sidebar, cx)
}

pub(crate) fn open_chat(
    cx: &mut TestAppContext,
    data: DemoShell,
) -> (Rc<Recorder>, Entity<Sidebar>, &mut VisualTestContext) {
    cx.update(|cx| ui::init(cx).expect("ui installs"));
    let recorder = Rc::new(Recorder::new(data));
    let shared = Rc::clone(&recorder);
    let (sidebar, cx) = cx.add_window_view(move |_, cx| {
        let content = cx.new(|_| Blank::default()).into();
        let clock = executor_clock(cx);
        let wiring: Wiring = (Rc::clone(&shared) as _, shared, content);
        Sidebar::new(wiring, (Scope::Chat, Preferences::for_chat(), clock, cx))
    });
    cx.simulate_resize(size(px(1200.0), px(800.0)));
    cx.run_until_parked();
    (recorder, sidebar, cx)
}

pub(crate) struct Floating {
    pub(crate) recorder: Rc<Recorder>,
    pub(crate) sidebar: Entity<Sidebar>,
    pub(crate) window: VisualTestContext,
}

impl Floating {
    pub(crate) fn top(&mut self) -> VisualTestContext {
        ui::testing::newest_window(&mut self.window)
    }
}

pub(crate) fn open_floating(
    cx: &mut TestAppContext,
    data: DemoShell,
) -> Floating {
    cx.update(|cx| {
        ui::init(cx).expect("ui installs");
        ui::testing::open_float_windows(cx);
    });
    let recorder = Rc::new(Recorder::new(data));
    let shared = Rc::clone(&recorder);
    let handle = cx.add_window(move |_, cx| {
        let content = cx.new(|_| Blank::default()).into();
        let clock = executor_clock(cx);
        let wiring: Wiring = (Rc::clone(&shared) as _, shared, content);
        Sidebar::new(wiring, (Scope::Window, Preferences::default(), clock, cx))
    });
    let sidebar = handle.entity(cx).expect("the window shows the sidebar");
    let owner: AnyWindowHandle = handle.into();
    let window = VisualTestContext::from_window(owner, cx);
    window.simulate_resize(size(px(1200.0), px(800.0)));
    cx.run_until_parked();
    Floating {
        recorder,
        sidebar,
        window,
    }
}
