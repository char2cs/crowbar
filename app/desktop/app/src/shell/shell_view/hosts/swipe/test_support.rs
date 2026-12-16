use gpui::TestAppContext;
use layout::{Edge, IdeDrawn, IdeStop};
use platform::{ScrollPhase, ScrollSample, ScrollVerdict};
use protocol::PaneId;
use webview::Call;

use crate::shell::shell_view::test_support::{Opened, open_started_shell};

pub(super) const VIEW: usize = 7;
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
}

impl Trackpad {
    pub(super) fn over_a_shell(cx: &mut TestAppContext) -> Self {
        let mut opened = open_started_shell(cx);
        let tall = gpui::size(gpui::px(1600.0), gpui::px(1400.0));
        opened.window.simulate_resize(tall);
        opened.window.update(|window, cx| {
            window.activate_window();
            cx.set_global(ui::Motion::reduced());
        });
        opened.window.run_until_parked();
        opened.shell.read_with(&opened.window, |shell, _| {
            shell.pane_area.swipes.wire.aim_at(Some(VIEW));
        });
        let chat = opened.pane.clone();
        Self {
            opened,
            chat,
            at: 1.0,
            pointer: (0.0, 0.0),
        }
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
        self.send(sample(phase, self.pointer, delta))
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
        let found = self.opened.window.debug_bounds(name);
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
                shell.layout.read(cx).ide_rest(&chat)
            })
            .expect("a chat's group")
            .from
    }

    pub(super) fn held(&mut self) -> Option<IdeDrawn> {
        let chat = self.chat.clone();
        self.opened
            .shell
            .read_with(&self.opened.window, |shell, cx| {
                shell.layout.read(cx).catch_ide(&chat)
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
    let mut pad = Trackpad::over_a_shell(cx);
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
