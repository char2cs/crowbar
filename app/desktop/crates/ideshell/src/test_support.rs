use std::cell::Cell;
use std::rc::Rc;

use gpui::{
    Bounds, Context, IntoElement, ParentElement, Render, ScrollHandle, Styled, TestAppContext,
    Window, div, point, px, size,
};
use protocol::PaneId;
use ui::{MenuAction, MenuItem, Motion, Theme};

use crate::tabbar::action::tab_action::TabAction;
use crate::tabbar::action::tab_actions::{TabActions, TabMenu, TabMove, TabOverflow};
use crate::tabbar::drag::strip_drag::StripDrag;
use crate::tabbar::look::tab_look::TabLook;
use crate::tabbar::strip::overflow_entry::OverflowEntry;
use crate::tabbar::strip::pane_strip::PaneStrip;
use crate::tabbar::tab::end::tab_end::TabEnd;
use crate::tabbar::tab::strip_tab::StripTab;
use crate::tabbar::tab::tab_state::TabState;

const CENTRES: [f32; 3] = [50.0, 150.0, 250.0];
const WIDTH: f32 = 100.0;
const HEIGHT: f32 = 32.0;

pub(crate) fn dragged(
    from: usize,
    moves: &[f32],
) -> StripDrag {
    let press = point(px(CENTRES.get(from).copied().unwrap_or_default()), px(16.0));
    let pane = PaneId::new("a").expect("id");
    let slot = |centre: f32| {
        let origin = point(px(centre - WIDTH / 2.0), px(0.0));
        Bounds::new(origin, size(px(WIDTH), px(HEIGHT)))
    };
    let mut drag = StripDrag::new((pane, from), press, CENTRES.map(slot).to_vec());
    for shift in moves {
        drag.moved(point(press.x + px(*shift), press.y));
    }
    drag
}

pub(crate) fn themed(cx: &mut TestAppContext) {
    cx.update(|cx| {
        ui::init(cx).expect("ui init");
        Theme::default().install(cx);
        cx.set_global(Motion::default());
    });
}

fn loose_tab(name: &str) -> StripTab {
    let nothing: TabAction = Rc::new(|_, _| {});
    let actions = TabActions {
        select: Rc::clone(&nothing),
        close: Rc::clone(&nothing),
        remove: nothing,
        keep: None,
    };
    StripTab {
        pane: PaneId::new(name).expect("valid"),
        look: TabLook::plain(format!("A rather long tab title {name}")),
        state: TabState::Idle,
        end: TabEnd::Close,
        menu: Rc::new(|_| Rc::from(Vec::new())),
        actions,
        ringed: false,
    }
}

fn entry_named(name: &str) -> OverflowEntry {
    OverflowEntry {
        label: name.to_owned().into(),
        state: TabState::Idle,
        select: Rc::new(|_, _| {}),
    }
}

pub(crate) type Moves = Rc<std::cell::RefCell<Vec<(String, usize)>>>;

pub(crate) const CHOSEN: usize = usize::MAX;

fn chosen(
    tab: StripTab,
    moves: &Moves,
) -> StripTab {
    let (moves, name) = (Rc::clone(moves), tab.pane.as_str().to_owned());
    let select: TabAction = Rc::new(move |_, _| moves.borrow_mut().push((name.clone(), CHOSEN)));
    let TabActions {
        close,
        remove,
        keep,
        ..
    } = tab.actions;
    let actions = TabActions {
        select,
        close,
        remove,
        keep,
    };
    StripTab { actions, ..tab }
}

fn strip_of(held: &Narrow) -> PaneStrip {
    let nothing: TabAction = Rc::new(|_, _| {});
    let moved = Rc::clone(&held.moves);
    let reorder: TabMove = Rc::new(move |pane, index, _, _| {
        moved.borrow_mut().push((pane.as_str().to_owned(), index));
    });
    let names: Vec<String> = (0..held.tabs).map(|index| format!("t{index}")).collect();
    let listed = names.clone();
    let (menus, entries) = (Rc::clone(&held.asked.menus), Rc::clone(&held.asked.entries));
    let tabs = names
        .iter()
        .map(|name| chosen(loose_tab(name), &held.moves))
        .map(|tab| StripTab {
            menu: asking(&menus),
            ..tab
        })
        .collect();
    let overflow: TabOverflow = Rc::new(move |_| {
        entries.set(entries.get() + 1);
        listed.iter().map(|name| entry_named(name)).collect()
    });
    PaneStrip {
        key: PaneId::new("t0").expect("valid"),
        scroll: held.scroll.clone(),
        split: Rc::clone(&nothing),
        close: Rc::clone(&nothing),
        tabs,
        shown: Some(held.shown),
        reorder,
        add: nothing,
        keys: Rc::new(|_, _, _| {}),
        overflow,
        lead: held.corner.0,
        drag: held.corner.1.clone(),
    }
}

#[derive(Default)]
pub(crate) struct Asked {
    pub(crate) menus: Rc<Cell<usize>>,
    pub(crate) entries: Rc<Cell<usize>>,
}

fn close_row() -> MenuItem {
    MenuItem::Action(MenuAction::new("Close", |_, _| {}))
}

fn asking(menus: &Rc<Cell<usize>>) -> TabMenu {
    let menus = Rc::clone(menus);
    Rc::new(move |_| {
        menus.set(menus.get() + 1);
        Rc::from(vec![close_row()])
    })
}

pub(crate) struct Narrow {
    tabs: usize,
    shown: usize,
    width: f32,
    moves: Moves,
    asked: Asked,
    scroll: ScrollHandle,
    corner: (f32, Option<TabAction>),
}

impl Narrow {
    pub(crate) fn new(
        shape: (usize, usize, f32),
        held: (Moves, Asked),
    ) -> Self {
        let ((tabs, shown, width), (moves, asked)) = (shape, held);
        Self {
            tabs,
            shown,
            width,
            moves,
            asked,
            scroll: ScrollHandle::new(),
            corner: (0.0, None),
        }
    }
}

impl Render for Narrow {
    fn render(
        &mut self,
        _: &mut Window,
        _: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        div().w(px(self.width)).child(strip_of(self))
    }
}

pub(crate) fn opened(
    cx: &mut TestAppContext,
    (tabs, width): (usize, f32),
) -> &mut gpui::VisualTestContext {
    opened_showing(cx, (tabs, 0, width))
}

pub(crate) fn opened_showing(
    cx: &mut TestAppContext,
    shape: (usize, usize, f32),
) -> &mut gpui::VisualTestContext {
    opened_with(cx, shape, Moves::default())
}

pub(crate) fn opened_with(
    cx: &mut TestAppContext,
    shape: (usize, usize, f32),
    moves: Moves,
) -> &mut gpui::VisualTestContext {
    opened_asking(cx, shape, (moves, Asked::default()))
}

pub(crate) fn opened_in_corner(
    cx: &mut TestAppContext,
    shape: (usize, f32),
    corner: (f32, Rc<Cell<usize>>),
) -> &mut gpui::VisualTestContext {
    let ((tabs, width), (lead, drags)) = (shape, corner);
    themed(cx);
    let drag: TabAction = Rc::new(move |_, _| drags.set(drags.get() + 1));
    let (_, cx) = cx.add_window_view(move |_, _| Narrow {
        corner: (lead, Some(drag)),
        ..Narrow::new((tabs, 0, width), (Moves::default(), Asked::default()))
    });
    cx.run_until_parked();
    cx
}

pub(crate) fn opened_asking(
    cx: &mut TestAppContext,
    shape: (usize, usize, f32),
    (moves, asked): (Moves, Asked),
) -> &mut gpui::VisualTestContext {
    themed(cx);
    let (_, cx) = cx.add_window_view(move |_, _| Narrow::new(shape, (moves, asked)));
    cx.run_until_parked();
    cx
}
