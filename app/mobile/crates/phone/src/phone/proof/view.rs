use gpui::{
    Context, Div, InteractiveElement as _, IntoElement, MouseButton, ParentElement as _, Render,
    Styled as _, Subscription, Window, black, div, px,
};
use sheet::{Answer, Phase};
use stage::{Gesture, List, Moment, Motion, Page, PagePlace, Scene, Stage, Touch};
use ui::{Surface, Theme, Wordmark};
use webview::{Handle, KeyboardMotion, Placement, Visibility};

use crate::phone::boot::look;
use crate::phone::proof::sight::{HEADER, web_page};

const KEYBOARD_CURVE: usize = 7;
const MARK_WIDTH: f32 = 220.0;
const TITLE_TOP: f32 = 62.0;
const TITLE_LEFT: f32 = 24.0;
const TITLE_SIZE: f32 = 24.0;

#[derive(Debug)]
pub struct View {
    stage: Stage,
    chosen: Option<Gesture>,
    page: Handle,
    placed: Option<Placement>,
    keyboard: f32,
    _system: Subscription,
}

impl View {
    #[must_use]
    pub fn new(
        page: Handle,
        window: &Window,
    ) -> Self {
        let width = window.viewport_size().width.into();
        Self {
            stage: Stage::resting(Page::Threads, 0, width),
            chosen: None,
            page,
            placed: None,
            keyboard: 0.0,
            _system: look::follow_the_system(window),
        }
    }

    pub fn choose(
        &mut self,
        touch: Touch,
        moment: Moment,
    ) -> Option<Gesture> {
        self.chosen = self.stage.gesture(touch, List::default(), moment);
        self.chosen
    }

    pub fn hear(
        &mut self,
        answer: &Answer,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let moment = moment(window, cx);
        match *answer {
            Answer::Slide {
                travelled,
                speed,
                phase,
                ..
            } => self.slide(phase, (travelled.x, speed.x), moment),
            Answer::Keyboard {
                height, duration, ..
            } => self.make_room((height, duration), window, moment),
            _ => return,
        }
        cx.notify();
    }

    fn slide(
        &mut self,
        phase: Phase,
        (travelled, speed): (f32, f32),
        moment: Moment,
    ) {
        match phase {
            Phase::Began => self
                .chosen
                .take()
                .map_or((), |gesture| self.stage.begin(gesture, moment)),
            Phase::Moved => self.stage.follow(travelled, moment),
            Phase::Ended => self.stage.release(speed, moment),
            Phase::Cancelled => self.stage.release(0.0, moment),
        }
    }

    fn tapped(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.stage.opened() != Page::Threads {
            return;
        }
        self.stage.open(Page::Thread, moment(window, cx));
        cx.notify();
    }

    fn make_room(
        &mut self,
        (height, duration): (f32, f32),
        window: &Window,
        moment: Moment,
    ) {
        self.keyboard = height;
        let motion = KeyboardMotion {
            height: height.into(),
            seconds: duration.into(),
            curve: KEYBOARD_CURVE,
        };
        let scene = self.stage.scene(moment);
        let Some(placement) = web_page(&scene, self.free(window)) else {
            return;
        };
        said(self.page.place_with_keyboard(placement, motion));
        self.placed = Some(placement);
    }

    fn free(
        &self,
        window: &Window,
    ) -> (f32, f32) {
        let size = window.viewport_size();
        (size.width.into(), f32::from(size.height) - self.keyboard)
    }

    fn place_the_page(
        &mut self,
        scene: &Scene,
        window: &Window,
    ) {
        let placement = web_page(scene, self.free(window));
        if placement == self.placed {
            return;
        }
        if let Some(placement) = placement {
            said(self.page.place(placement));
        }
        if placement.is_some() != self.placed.is_some() {
            let shown = placement.map_or(Visibility::Hidden, |_| Visibility::Shown);
            said(self.page.set_visibility(shown));
        }
        let shade = scene.pages.iter().find(|place| place.page == Page::Thread);
        said(self.page.darken(shade.map_or(0.0, |place| place.shade)));
        self.placed = placement;
    }

    fn drawn(
        place: PagePlace,
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> Div {
        let theme = Theme::of(window, cx);
        let palette = theme.palette(Surface::Window);
        let mark = Wordmark::new(px(MARK_WIDTH)).color(palette.foreground());
        let page = div()
            .debug_selector(move || format!("page-{:?}", place.page))
            .absolute()
            .top_0()
            .bottom_0()
            .left(px(place.x))
            .w(px(place.width))
            .bg(palette.background())
            .border_l_1()
            .border_color(palette.border());
        let content = match place.page {
            Page::Threads => div()
                .size_full()
                .flex()
                .items_center()
                .justify_center()
                .child(mark),
            page => div()
                .h(px(HEADER))
                .pt(px(TITLE_TOP))
                .pl(px(TITLE_LEFT))
                .font_family(theme.heading_family())
                .text_size(px(TITLE_SIZE))
                .text_color(palette.foreground())
                .child(format!("{page:?}")),
        };
        page.child(content)
            .child(div().absolute().inset_0().bg(black().opacity(place.shade)))
    }
}

pub fn moment(
    window: &Window,
    cx: &gpui::App,
) -> Moment {
    let reduced = ui::Motion::of(cx).is_reduced().then_some(Motion::Reduced);
    Moment {
        now: cx.background_executor().now(),
        width: window.viewport_size().width.into(),
        motion: reduced.unwrap_or_default(),
    }
}

fn said(result: webview::Result<()>) {
    if let Err(error) = result {
        tracing::error!(%error, "the web page did not follow");
    }
}

impl Render for View {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let moment = moment(window, cx);
        self.stage.fit(moment);
        let scene = self.stage.scene(moment);
        self.place_the_page(&scene, window);
        if self.stage.is_moving(moment) {
            window.request_animation_frame();
        }
        let pages = scene.visible().map(|place| Self::drawn(*place, window, cx));
        div()
            .size_full()
            .overflow_hidden()
            .children(pages.collect::<Vec<_>>())
            .on_mouse_up(
                MouseButton::Left,
                cx.listener(|this, _, window, cx| this.tapped(window, cx)),
            )
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;
    use std::sync::Arc;
    use std::time::Duration;

    use gpui::{Entity, TestAppContext, VisualTestContext, size};
    use stage::Reach;
    use webview::{Bounds, Call, Config, Host, Kind, MockPlatform, ParentWindow};

    use super::*;
    use sheet::{KeyboardHolder, Point, Side};

    const KEYBOARD: Answer = Answer::Keyboard {
        height: 300.0,
        duration: 0.25,
        holder: KeyboardHolder::Web,
    };
    const LONG_ENOUGH: Duration = Duration::from_secs(5);
    const RIGHTWARD: Touch = Touch {
        x: 200.0,
        movement: (600.0, 20.0),
        across: Reach {
            before: 0.0,
            after: 0.0,
        },
        along: Reach {
            before: 0.0,
            after: 0.0,
        },
    };

    fn web_view(mock: &Rc<MockPlatform>) -> Handle {
        let bounds = Bounds {
            x: 0.0,
            y: 0.0,
            width: 400.0,
            height: 684.0,
        };
        let config = Config {
            url: "crowbar://local/proof".into(),
            bounds,
            kind: Kind::Core,
            visibility: Visibility::Hidden,
            background: None,
            initialization_script: None,
            on_ipc: Arc::new(|_| {}),
            on_page: None,
        };
        let host = Host::with_platform(Rc::clone(mock) as Rc<_>);
        host.create_in(ParentWindow::UiKit(1), config).unwrap()
    }

    fn open(cx: &mut TestAppContext) -> (Entity<View>, Rc<MockPlatform>, &mut VisualTestContext) {
        cx.update(|cx| look::dress(cx).expect("the design system installs"));
        let mock = Rc::new(MockPlatform::default());
        let page = web_view(&mock);
        let (view, cx) = cx.add_window_view(move |window, _| View::new(page, window));
        cx.simulate_resize(size(px(400.0), px(800.0)));
        cx.executor().advance_clock(LONG_ENOUGH);
        cx.update(|window, _| window.refresh());
        cx.run_until_parked();
        (view, mock, cx)
    }

    fn last_place(mock: &MockPlatform) -> Option<Placement> {
        mock.calls().iter().rev().find_map(|call| match call {
            Call::Place { placement, .. } | Call::PlaceWithKeyboard { placement, .. } => {
                Some(*placement)
            },
            _ => None,
        })
    }

    fn last_sight(mock: &MockPlatform) -> Option<Visibility> {
        mock.calls().iter().rev().find_map(|call| match call {
            Call::SetVisibility { visibility, .. } => Some(*visibility),
            _ => None,
        })
    }

    fn slide(
        phase: Phase,
        x: f32,
    ) -> Answer {
        Answer::Slide {
            side: Side::Page,
            at: Point { x: 200.0, y: 400.0 },
            travelled: Point { x, y: 0.0 },
            speed: Point { x: 0.0, y: 0.0 },
            phase,
        }
    }

    fn drag(
        view: &Entity<View>,
        travelled: f32,
        cx: &mut VisualTestContext,
    ) {
        view.update_in(cx, |view, window, cx| {
            let moment = moment(window, cx);
            assert!(view.choose(RIGHTWARD, moment).is_some());
            view.hear(&slide(Phase::Began, 0.0), window, cx);
            view.hear(&slide(Phase::Moved, travelled), window, cx);
        });
        cx.run_until_parked();
    }

    #[gpui::test]
    fn the_web_page_hangs_on_the_page_that_the_finger_moves(cx: &mut TestAppContext) {
        let (view, mock, cx) = open(cx);
        assert_eq!(last_sight(&mock), Some(Visibility::Hidden));
        view.update_in(cx, |view, window, cx| {
            view.stage = Stage::resting(Page::Thread, 0, moment(window, cx).width);
        });
        drag(&view, 100.0, cx);
        let page = cx.debug_bounds("page-Thread").expect("the thread's page");
        let web = last_place(&mock).expect("the web page is placed");
        assert_eq!(page.origin.x, px(100.0));
        assert!((web.page.x - 100.0).abs() < 0.01, "{web:?}");
        assert!((web.clip.width - 300.0).abs() < 0.01, "{web:?}");
    }

    #[gpui::test]
    fn the_keyboard_takes_its_room_from_the_web_page(cx: &mut TestAppContext) {
        let (view, mock, cx) = open(cx);
        view.update_in(cx, |view, window, cx| {
            let moment = moment(window, cx);
            view.stage = Stage::resting(Page::Thread, 0, moment.width);
            view.hear(&KEYBOARD, window, cx);
        });
        let web = last_place(&mock).expect("the web page is placed");
        assert!((web.page.height - 384.0).abs() < 0.01, "{web:?}");
    }
}
