use gpui::{
    App, Context, DispatchPhase, Entity, Hitbox, HitboxBehavior, IntoElement, MouseDownEvent,
    MouseEvent, MouseMoveEvent, Pixels, ScrollDelta, ScrollEvent, ScrollHandle, Styled, TouchPhase,
    Window, canvas,
};
use sidebar::SwipeSample;

use crate::sidebar::Sidebar;

impl Sidebar {
    pub(crate) fn swipe_input(
        &self,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let (sidebar, tracking) = (cx.entity(), self.is_tracking_fingers());
        let marks = self.scrolls.marks.clone();
        canvas(
            |bounds, window, _| window.insert_hitbox(bounds, HitboxBehavior::Normal),
            move |_, column, window, _| {
                listen_for_scrolls(sidebar.clone(), (column, marks), window);
                tracking.then(|| listen_for_the_pointer(&sidebar, window));
            },
        )
        .absolute()
        .top_0()
        .left_0()
        .size_full()
    }
}

fn listen_for_scrolls(
    sidebar: Entity<Sidebar>,
    (column, marks): (Hitbox, ScrollHandle),
    window: &mut Window,
) {
    window.on_mouse_event(move |event: &ScrollEvent, phase, window, cx| {
        let held = sidebar.read(cx).pull.is_tracking();
        let over_column = column.should_handle_scroll(window) && !scrolls_under(&marks, window);
        let ours = phase == DispatchPhase::Capture && (held || over_column);
        take_scroll(&sidebar, sample_of(event).filter(|_| ours), window, cx);
    });
}

fn scrolls_under(
    handle: &ScrollHandle,
    window: &Window,
) -> bool {
    let overflows = handle.max_offset().x > Pixels::ZERO;
    overflows && handle.bounds().contains(&window.mouse_position())
}

fn take_scroll(
    sidebar: &Entity<Sidebar>,
    sample: Option<SwipeSample>,
    window: &mut Window,
    cx: &mut App,
) {
    let Some(sample) = sample else {
        return;
    };
    if sidebar.update(cx, |this, cx| this.take_sample(sample, window, cx)) {
        cx.stop_propagation();
    }
}

fn listen_for_the_pointer(
    sidebar: &Entity<Sidebar>,
    window: &mut Window,
) {
    cancel_on::<MouseMoveEvent>(sidebar.clone(), window);
    cancel_on::<MouseDownEvent>(sidebar.clone(), window);
}

fn cancel_on<E: MouseEvent>(
    sidebar: Entity<Sidebar>,
    window: &mut Window,
) {
    window.on_mouse_event(move |_: &E, _, window, cx| cancel_gestures(&sidebar, window, cx));
}

pub(super) fn cancel_gestures(
    sidebar: &Entity<Sidebar>,
    window: &mut Window,
    cx: &mut App,
) {
    sidebar.update(cx, |this, cx| this.cancel_fingers(window, cx));
}

fn sample_of(event: &ScrollEvent) -> Option<SwipeSample> {
    let ScrollDelta::Pixels(delta) = event.delta else {
        return None;
    };
    let (dx, dy) = (f32::from(delta.x), f32::from(delta.y));
    Some(match event.touch_phase {
        TouchPhase::Started => SwipeSample::Began { dx, dy },
        TouchPhase::Moved => SwipeSample::Moved { dx, dy },
        TouchPhase::Ended => SwipeSample::Ended,
        TouchPhase::Cancelled => SwipeSample::Cancelled,
    })
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;
    use std::time::{Duration, Instant};

    use gpui::{
        Entity, Modifiers, MouseButton, ScrollDelta, ScrollEvent, TouchPhase, VisualTestContext,
        size,
    };

    use crate::sidebar::Sidebar;
    use crate::test_support::prelude::*;
    use crate::test_support::{Recorder, press};

    const GLIDE: Duration = Duration::from_millis(300);

    type Opener = fn(
        &mut TestAppContext,
        DemoShell,
    ) -> (Rc<Recorder>, Entity<Sidebar>, &mut VisualTestContext);

    struct Swiped<'a> {
        recorder: Rc<Recorder>,
        sidebar: Entity<Sidebar>,
        time: Rc<Cell<Instant>>,
        cx: &'a mut VisualTestContext,
    }

    impl<'a> Swiped<'a> {
        fn open(
            cx: &'a mut TestAppContext,
            data: DemoShell,
        ) -> Self {
            Self::opened_by(open, (cx, data))
        }

        fn opened_by(
            opener: Opener,
            (cx, data): (&'a mut TestAppContext, DemoShell),
        ) -> Self {
            let (recorder, sidebar, cx) = opener(cx, data);
            cx.simulate_resize(size(px(1200.0), px(320.0)));
            let time = Rc::new(Cell::new(Instant::now()));
            let read = Rc::clone(&time);
            sidebar.update(cx, |this, _| this.clock = Rc::new(move || read.get()));
            sidebar.update_in(cx, |_, window, _| window.activate_window());
            cx.run_until_parked();
            Self {
                recorder,
                sidebar,
                time,
                cx,
            }
        }

        fn scroll(
            &mut self,
            touch_phase: TouchPhase,
            (dx, dy): (f32, f32),
        ) {
            self.cx.simulate_event(ScrollEvent {
                position: point(px(100.0), px(200.0)),
                delta: ScrollDelta::Pixels(point(px(dx), px(dy))),
                touch_phase,
                ..ScrollEvent::default()
            });
            self.cx.run_until_parked();
        }

        fn swipe(
            &mut self,
            dx: f32,
        ) {
            self.scroll(TouchPhase::Started, (0.0, 0.0));
            self.scroll(TouchPhase::Moved, (dx, 0.0));
        }

        fn lift(&mut self) {
            self.scroll(TouchPhase::Ended, (0.0, 0.0));
        }

        fn settle(&mut self) {
            self.time.set(self.time.get() + GLIDE);
            self.sidebar.update(self.cx, |_, cx| cx.notify());
            self.cx.run_until_parked();
        }

        fn progress(&mut self) -> Option<f32> {
            let blend = self.sidebar.read_with(self.cx, Sidebar::space_blend);
            blend.map(|blend| blend.progress)
        }

        fn listed(&mut self) -> bool {
            self.sidebar
                .read_with(self.cx, |this, _| this.overview.is_some())
        }

        fn scrolled(&mut self) -> f32 {
            self.sidebar.update(self.cx, |this, _| tree_offset(this))
        }
    }

    fn tree_offset(sidebar: &mut Sidebar) -> f32 {
        let project = sidebar.data.active_project().expect("a space");
        -f32::from(sidebar.scrolls.of_space(&project).offset().y)
    }

    fn selected(space: &str) -> Vec<Command> {
        vec![Command::SelectProject(ProjectId::from(space))]
    }

    #[gpui::test]
    fn a_swipe_past_a_quarter_selects_the_next_space(cx: &mut TestAppContext) {
        let mut swiped = Swiped::open(cx, DemoShell::rich());
        swiped.swipe(-60.0);
        assert_eq!(swiped.progress(), Some(0.3), "tracking the fingers");
        assert_eq!(swiped.recorder.sent(), vec![], "nothing before the lift");
        swiped.lift();
        assert_eq!(swiped.recorder.sent(), selected("website"));
        assert_eq!(swiped.progress(), Some(0.3), "glides on, not from 0");
        swiped.settle();
        assert_eq!(swiped.progress(), None);
    }

    #[gpui::test]
    fn the_swipe_wraps_from_the_last_space_to_the_first(cx: &mut TestAppContext) {
        let cases = [("api", -60.0, "inv"), ("inv", 60.0, "api")];
        for (from, dx, to) in cases {
            let mut swiped = Swiped::open(&mut *cx, DemoShell::rich());
            let first = Command::SelectProject(ProjectId::from(from));
            swiped
                .sidebar
                .update(swiped.cx, |this, cx| this.send(first, cx));
            swiped.settle();
            swiped.swipe(dx);
            swiped.lift();
            assert_eq!(swiped.recorder.sent()[1..], selected(to), "from {from}");
        }
    }

    #[gpui::test]
    fn a_swipe_short_of_a_quarter_goes_back(cx: &mut TestAppContext) {
        let mut swiped = Swiped::open(cx, DemoShell::rich());
        swiped.swipe(-20.0);
        swiped.scroll(TouchPhase::Moved, (-10.0, 0.0));
        swiped.lift();
        assert_eq!(swiped.progress(), Some(0.15), "glides back from there");
        swiped.settle();
        assert_eq!(swiped.progress(), None);
        assert_eq!(swiped.recorder.sent(), vec![]);
    }

    #[gpui::test]
    fn a_horizontal_swipe_and_its_momentum_do_not_scroll_the_tree(cx: &mut TestAppContext) {
        let mut swiped = Swiped::open(cx, DemoShell::rich());
        swiped.scroll(TouchPhase::Started, (0.0, 0.0));
        swiped.scroll(TouchPhase::Moved, (-30.0, -20.0));
        swiped.scroll(TouchPhase::Moved, (-10.0, -40.0));
        swiped.lift();
        swiped.settle();
        swiped.scroll(TouchPhase::Moved, (-30.0, -20.0));
        assert_eq!(swiped.scrolled(), 0.0);
        swiped.scroll(TouchPhase::Started, (0.0, 0.0));
        swiped.scroll(TouchPhase::Moved, (0.0, -40.0));
        assert!(swiped.scrolled() > 0.0, "a vertical gesture still scrolls");
    }

    #[gpui::test]
    fn scrolling_without_a_started_phase_changes_nothing(cx: &mut TestAppContext) {
        let mut swiped = Swiped::open(cx, DemoShell::rich());
        swiped.scroll(TouchPhase::Moved, (-90.0, 0.0));
        swiped.lift();
        assert_eq!(swiped.progress(), None);
        assert_eq!(swiped.recorder.sent(), vec![]);
    }

    #[gpui::test]
    fn one_space_or_an_open_view_ignores_the_swipe(cx: &mut TestAppContext) {
        let cases = [(DemoShell::alone(), false), (DemoShell::rich(), true)];
        for (data, listed) in cases {
            let mut swiped = Swiped::open(&mut *cx, data);
            swiped
                .cx
                .update(|_, cx| cx.set_global(ui::Motion::reduced()));
            listed.then(|| press(swiped.cx, "space-button"));
            swiped.swipe(-60.0);
            swiped.lift();
            assert_eq!(swiped.progress(), None, "listed: {listed}");
            assert_eq!(swiped.recorder.sent(), vec![], "listed: {listed}");
        }
    }

    #[gpui::test]
    fn a_chat_sidebar_neither_swipes_spaces_nor_pulls_the_overview(cx: &mut TestAppContext) {
        let mut swiped = Swiped::opened_by(open_chat, (cx, DemoShell::rich()));
        swiped.sidebar.update_in(swiped.cx, Sidebar::toggle);
        swiped.swipe(-60.0);
        swiped.lift();
        swiped.scroll(TouchPhase::Started, (0.0, 0.0));
        swiped.scroll(TouchPhase::Moved, (0.0, 90.0));
        assert_eq!((swiped.progress(), swiped.listed()), (None, false));
        assert_eq!(swiped.recorder.sent(), vec![]);
    }

    type Input = (&'static str, fn(&mut VisualTestContext));

    const OUTSIDE: (f32, f32) = (900.0, 100.0);

    fn move_mouse(cx: &mut VisualTestContext) {
        let at = point(px(OUTSIDE.0), px(OUTSIDE.1));
        cx.simulate_mouse_move(at, None, Modifiers::none());
    }

    fn press_mouse(cx: &mut VisualTestContext) {
        let at = point(px(OUTSIDE.0), px(OUTSIDE.1));
        cx.simulate_mouse_down(at, MouseButton::Left, Modifiers::none());
    }

    fn press_key(cx: &mut VisualTestContext) {
        cx.simulate_keystrokes("a");
    }

    fn leave_window(cx: &mut VisualTestContext) {
        cx.deactivate_window();
    }

    const INPUTS: [Input; 4] = [
        ("mouse move", move_mouse),
        ("mouse down", press_mouse),
        ("key down", press_key),
        ("window deactivation", leave_window),
    ];

    #[gpui::test]
    fn the_next_real_input_settles_a_stranded_pull(cx: &mut TestAppContext) {
        for (name, input) in INPUTS {
            let mut swiped = Swiped::open(&mut *cx, DemoShell::rich());
            swiped
                .cx
                .update(|_, cx| cx.set_global(ui::Motion::reduced()));
            swiped.scroll(TouchPhase::Started, (0.0, 0.0));
            swiped.scroll(TouchPhase::Moved, (0.0, 90.0));
            assert!(swiped.listed(), "{name}: stranded");
            input(swiped.cx);
            swiped.cx.run_until_parked();
            swiped.settle();
            assert!(!swiped.listed(), "{name}: gone");
            swiped.scroll(TouchPhase::Moved, (0.0, 90.0));
            assert!(!swiped.listed(), "{name}: no longer tracking");
        }
    }

    #[gpui::test]
    fn the_next_real_input_settles_a_stranded_swipe(cx: &mut TestAppContext) {
        for (name, input) in INPUTS {
            let mut swiped = Swiped::open(&mut *cx, DemoShell::rich());
            swiped.swipe(-60.0);
            assert_eq!(swiped.progress(), Some(0.3), "{name}: stranded");
            input(swiped.cx);
            swiped.cx.run_until_parked();
            swiped.settle();
            assert_eq!(swiped.progress(), None, "{name}: back at 0");
            assert_eq!(swiped.recorder.sent(), vec![], "{name}");
            swiped.scroll(TouchPhase::Moved, (-90.0, 0.0));
            assert_eq!(swiped.progress(), None, "{name}: no longer tracking");
        }
    }
}
