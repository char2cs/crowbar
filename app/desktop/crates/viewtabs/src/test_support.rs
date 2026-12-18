#![cfg(test)]

use std::cell::{Cell, RefCell};
use std::rc::Rc;

use gpui::{
    App, AppContext, Context, Entity, InteractiveElement, IntoElement, ParentElement, Render,
    StatefulInteractiveElement, Styled, TestAppContext, VisualTestContext, Window, div, px,
};
use layout::TabId;
use protocol::PaneId;
use ui::{DragGhost, DraggedRow, Motion, Theme};

use crate::strip_facts::event::Event;
use crate::tab::MemberView;
use crate::tab::TabView;
use crate::tab_bar::TabBar;

pub(crate) struct Harness<'a> {
    pub(crate) bar: Entity<TabBar>,
    pub(crate) cx: &'a mut VisualTestContext,
    pub(crate) events: Rc<RefCell<Vec<Event>>>,
}

pub(crate) fn view(
    id: u64,
    panes: &[&str],
) -> TabView {
    let members = panes
        .iter()
        .map(|name| MemberView {
            pane: PaneId::new(*name).expect("id"),
            label: (*name).to_owned().into(),
            provisional: false,
            working: false,
            kind: crate::tab::MemberKind::Chat,
            mark: None,
            focus: crate::tab::MemberFocus::Focused,
        })
        .collect();
    TabView {
        id: TabId(id),
        members,
        pinned: false,
    }
}

pub(crate) fn pinned(
    id: u64,
    panes: &[&str],
) -> TabView {
    TabView {
        pinned: true,
        ..view(id, panes)
    }
}

fn bar_counting() -> TabBar {
    let next = Cell::new(50);
    TabBar::new(move || TabId(next.replace(next.get() + 1)))
}

fn record_events(
    bar: &Entity<TabBar>,
    sink: Rc<RefCell<Vec<Event>>>,
    cx: &mut App,
) {
    cx.subscribe(bar, move |_, event: &Event, _| {
        sink.borrow_mut().push(event.clone());
    })
    .detach();
}

pub(crate) fn open(
    cx: &mut TestAppContext,
    tabs: Vec<TabView>,
    active: u64,
) -> Harness<'_> {
    cx.update(|cx| {
        ui::init(cx).expect("ui init");
        cx.set_global(Theme::default());
        cx.set_global(Motion::default());
    });
    let (bar, cx) = cx.add_window_view(|_, _| bar_counting());
    let events = Rc::new(RefCell::new(Vec::new()));
    let sink = Rc::clone(&events);
    cx.update(|_, cx| record_events(&bar, sink, cx));
    bar.update(cx, |bar, cx| bar.set_tabs(tabs, Some(TabId(active)), cx));
    cx.run_until_parked();
    Harness { bar, cx, events }
}

pub(crate) struct Floating {
    pub(crate) window: VisualTestContext,
}

pub(crate) fn open_floating(
    cx: &mut TestAppContext,
    tabs: Vec<TabView>,
    active: u64,
) -> Floating {
    cx.update(|cx| {
        ui::init(cx).expect("ui init");
        cx.set_global(Theme::default());
        cx.set_global(Motion::default());
        ui::testing::open_float_windows(cx);
    });
    let window = cx.add_window(|_, _| bar_counting());
    let bar = window.entity(cx).expect("the strip");
    let owner: gpui::AnyWindowHandle = window.into();
    let mut window = VisualTestContext::from_window(owner, cx);
    bar.update(&mut window, |bar, cx| {
        bar.set_tabs(tabs, Some(TabId(active)), cx);
    });
    window.run_until_parked();
    Floating { window }
}

pub(crate) const ROW_SOURCE_Y: f32 = 100.0;
const ROW_SOURCE_SIZE: f32 = 8.0;

struct RowSource {
    bar: Entity<TabBar>,
}

impl Render for RowSource {
    fn render(
        &mut self,
        _: &mut Window,
        _: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let payload = DraggedRow {
            row: "t9".into(),
            chat: Some("t9".into()),
            file: None,
        };
        let source = div()
            .id("row-source")
            .absolute()
            .top(px(ROW_SOURCE_Y))
            .left_0()
            .size(px(ROW_SOURCE_SIZE))
            .on_drag(payload, |_, _, _, cx| {
                cx.new(|_| DragGhost::new("t9", ROW_SOURCE_SIZE))
            });
        div().size_full().child(self.bar.clone()).child(source)
    }
}

pub(crate) fn open_under_row_source(
    cx: &mut TestAppContext,
    tabs: Vec<TabView>,
    active: u64,
) -> Harness<'_> {
    cx.update(|cx| {
        ui::init(cx).expect("ui init");
        cx.set_global(Theme::default());
        cx.set_global(Motion::default());
    });
    let (host, cx) = cx.add_window_view(|_, cx| RowSource {
        bar: cx.new(|_| bar_counting()),
    });
    let bar = host.read_with(cx, |host, _| host.bar.clone());
    let events = Rc::new(RefCell::new(Vec::new()));
    let sink = Rc::clone(&events);
    cx.update(|_, cx| record_events(&bar, sink, cx));
    bar.update(cx, |bar, cx| bar.set_tabs(tabs, Some(TabId(active)), cx));
    cx.run_until_parked();
    Harness { bar, cx, events }
}

#[cfg(target_os = "macos")]
struct Pushed {
    bar: Entity<TabBar>,
    by: f32,
}

#[cfg(target_os = "macos")]
impl Render for Pushed {
    fn render(
        &mut self,
        _: &mut Window,
        _: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        div()
            .relative()
            .left(px(self.by))
            .size_full()
            .child(self.bar.clone())
    }
}

#[cfg(target_os = "macos")]
pub(crate) fn open_pushed(
    cx: &mut TestAppContext,
    tabs: Vec<TabView>,
    by: f32,
) -> Harness<'_> {
    cx.update(|cx| {
        ui::init(cx).expect("ui init");
        cx.set_global(Theme::default());
        cx.set_global(Motion::default());
    });
    let (host, cx) = cx.add_window_view(|_, cx| Pushed {
        bar: cx.new(|_| bar_counting()),
        by,
    });
    let bar = host.read_with(cx, |host, _| host.bar.clone());
    let events = Rc::new(RefCell::new(Vec::new()));
    let active = tabs.last().map(|tab| tab.id);
    bar.update(cx, |bar, cx| bar.set_tabs(tabs, active, cx));
    cx.run_until_parked();
    Harness { bar, cx, events }
}
