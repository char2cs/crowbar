use gpui::{TestAppContext, VisualTestContext};
use layout::{Edge, IdeDrawn, IdeStop, TabId};
use platform::{ScrollPhase, ScrollSample, ScrollVerdict};
use protocol::PaneId;
use webview::Call;

use crate::shell::shell_view::pips::test_support::{float_at, tab_of};
use crate::shell::shell_view::tests::{Opened, open_started_shell};

pub(super) const VIEW: usize = 9;
pub(super) const HEADER: &str = r#"{"handle":true,"x":null,"y":null}"#;
pub(super) const MESSAGES: &str = r#"{"handle":false,"x":null,"y":{"back":true,"ahead":true}}"#;

const FRAME: f64 = 0.016;
const STEP: f64 = 40.0;
const STEPS: usize = 6;

pub(super) fn sample(
    phase: ScrollPhase,
    position: (f64, f64),
    (dx, dy): (f64, f64),
) -> ScrollSample {
    ScrollSample {
        window_view: Some(VIEW),
        position,
        dx,
        dy,
        phase,
        inverted: true,
        ctrl: false,
        at: 0.0,
    }
}

pub(super) const fn step_toward(edge: Edge) -> (f64, f64) {
    match edge {
        Edge::Left => (-STEP, 0.0),
        Edge::Right => (STEP, 0.0),
        Edge::Top => (0.0, -STEP),
        Edge::Bottom => (0.0, STEP),
    }
}

pub(super) struct Trackpad {
    pub(super) opened: Opened,
    pub(super) chat: PaneId,
    pub(super) at: f64,
    pub(super) pointer: (f64, f64),
    view: usize,
    floating: Option<VisualTestContext>,
}

fn tall(window: &mut VisualTestContext) {
    window.simulate_resize(gpui::size(gpui::px(1600.0), gpui::px(1400.0)));
    window.update(|window, cx| {
        window.activate_window();
        cx.set_global(ui::Motion::reduced());
    });
    window.run_until_parked();
}

impl Trackpad {
    pub(super) fn over_a_shell(cx: &mut TestAppContext) -> Self {
        let mut opened = open_started_shell(cx);
        tall(&mut opened.window);
        let chat = opened.pane.clone();
        Self {
            opened,
            chat,
            at: 1.0,
            pointer: (0.0, 0.0),
            view: VIEW,
            floating: None,
        }
    }

    pub(super) fn over_a_floating_window(
        mut opened: Opened,
        (tab, view): (TabId, u32),
    ) -> Self {
        let parent = webview::ParentWindow::X11(view);
        let mut floating = float_at(&mut opened, (tab, parent));
        tall(&mut floating);
        let chat = first_chat(&opened, tab);
        Self {
            opened,
            chat,
            at: 1.0,
            pointer: (0.0, 0.0),
            view: usize::try_from(view).unwrap_or_default(),
            floating: Some(floating),
        }
    }

    pub(super) fn window(&mut self) -> &mut VisualTestContext {
        self.floating.as_mut().unwrap_or(&mut self.opened.window)
    }

    pub(super) fn send(
        &mut self,
        sample: ScrollSample,
    ) -> ScrollVerdict {
        self.at += FRAME;
        let sample = ScrollSample {
            at: self.at,
            ..sample
        };
        let verdict = self
            .opened
            .shell
            .read_with(&self.opened.window, |shell, _| {
                shell.pane_area.swipes.wire.hear(sample)
            });
        self.opened.window.run_until_parked();
        verdict
    }

    pub(super) fn phase(
        &mut self,
        phase: ScrollPhase,
        delta: (f64, f64),
    ) -> ScrollVerdict {
        let sample = ScrollSample {
            window_view: Some(self.view),
            ..sample(phase, self.pointer, delta)
        };
        self.send(sample)
    }

    pub(super) fn touch(
        &mut self,
        pointer: (f64, f64),
    ) {
        self.pointer = pointer;
        self.phase(ScrollPhase::MayBegin, (0.0, 0.0));
        self.phase(ScrollPhase::Began, (0.0, 0.0));
    }

    pub(super) fn drag(
        &mut self,
        toward: Edge,
    ) -> ScrollVerdict {
        let delta = step_toward(toward);
        (0..STEPS)
            .map(|_| self.phase(ScrollPhase::Changed, delta))
            .last()
            .unwrap_or(ScrollVerdict::Pass)
    }

    pub(super) fn lift(&mut self) {
        self.phase(ScrollPhase::Ended, (0.0, 0.0));
    }

    pub(super) fn asked(&self) -> Vec<webview::Id> {
        let calls = self.opened.mock.calls().into_iter();
        calls
            .filter_map(|call| match call {
                Call::Ask { id, .. } => Some(id),
                _ => None,
            })
            .collect()
    }

    pub(super) fn answer(
        &mut self,
        reply: &str,
    ) {
        let view = self.asked().pop().expect("a page was asked");
        self.opened.mock.answer(view, reply).expect("it listens");
        self.opened.window.run_until_parked();
    }

    fn part(
        &mut self,
        name: String,
    ) -> gpui::Bounds<gpui::Pixels> {
        let name: &'static str = Box::leak(name.into_boxed_str());
        let found = self.window().debug_bounds(name);
        found.unwrap_or_else(|| panic!("{name} is not drawn"))
    }

    fn near_top(
        &mut self,
        name: String,
    ) -> (f64, f64) {
        let bounds = self.part(name);
        let x = f32::from(bounds.center().x);
        let y = f32::from(bounds.top()) + 10.0;
        (f64::from(x), f64::from(y))
    }

    pub(super) fn chat_header(&mut self) -> (f64, f64) {
        self.near_top(format!("pane-part-{}", self.chat))
    }

    pub(super) fn tab_bar(&mut self) -> (f64, f64) {
        self.near_top("pane-part-tab-bar".to_owned())
    }

    pub(super) fn content(
        &mut self,
        pane: &PaneId,
    ) -> (f64, f64) {
        self.near_top(format!("pane-part-{pane}"))
    }

    pub(super) fn rest(&mut self) -> IdeStop {
        let chat = self.chat.clone();
        self.opened
            .shell
            .read_with(&self.opened.window, |shell, cx| {
                shell.layout_holding(&chat).read(cx).ide_rest(&chat)
            })
            .expect("a chat's group")
            .from
    }

    pub(super) fn held(&mut self) -> Option<IdeDrawn> {
        let chat = self.chat.clone();
        self.opened
            .shell
            .read_with(&self.opened.window, |shell, cx| {
                shell.layout_holding(&chat).read(cx).catch_ide(&chat)
            })
    }

    pub(super) fn swipe_open_from_header(
        &mut self,
        toward: Edge,
    ) {
        let header = self.chat_header();
        self.touch(header);
        self.drag(toward);
        self.answer(HEADER);
        self.lift();
    }
}

pub(super) fn holding(cx: &mut TestAppContext) -> Trackpad {
    hold(Trackpad::over_a_shell(cx))
}

pub(super) fn hold(mut pad: Trackpad) -> Trackpad {
    let header = pad.chat_header();
    pad.touch(header);
    pad.answer(HEADER);
    pad.drag(Edge::Top);
    assert!(pad.held().is_some(), "held");
    pad
}

pub(super) fn assert_put_back(pad: &mut Trackpad) {
    assert_eq!(pad.held(), None, "the hold is released");
    assert!(matches!(pad.rest(), IdeStop::Closed(_)), "{:?}", pad.rest());
    let delta = step_toward(Edge::Top);
    pad.phase(ScrollPhase::Changed, delta);
    pad.lift();
    assert_eq!(pad.held(), None, "and stays released");
    assert!(matches!(pad.rest(), IdeStop::Closed(_)));
}

pub(super) fn first_chat(
    opened: &Opened,
    tab: TabId,
) -> PaneId {
    let chat = tab_of(opened, tab).and_then(|tab| tab.pane_ids().first().cloned());
    chat.expect("a chat in the tab")
}
