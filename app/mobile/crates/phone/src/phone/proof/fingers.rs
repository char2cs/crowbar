use gpui::{AnyWindowHandle, App, AsyncApp, Context, Entity, Window};
use sheet::{Answer, Point, Request};
use stage::{Gesture, Reach, Touch};
use webview::Handle;

use crate::phone::proof::view::{View, moment};

pub struct Fingers {
    window: AnyWindowHandle,
    view: Entity<View>,
    app: AsyncApp,
}

impl std::fmt::Debug for Fingers {
    fn fmt(
        &self,
        f: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        f.debug_struct("Fingers")
            .field("view", &self.view)
            .finish_non_exhaustive()
    }
}

impl Fingers {
    pub fn on(
        window: AnyWindowHandle,
        page: Handle,
        cx: &mut App,
    ) -> gpui::Result<Self> {
        let view = window.update(cx, |_, window, cx| {
            window.replace_root(cx, |window, _| View::new(page, window))
        })?;
        let app = cx.to_async();
        Ok(Self { window, view, app })
    }

    #[must_use]
    pub fn asked(
        &self,
        question: &str,
    ) -> Option<String> {
        let touch = touch(&Answer::from_json(question).ok()?)?;
        let gesture = self.with_view(|view, window, cx| view.choose(touch, moment(window, cx)));
        swipe(gesture.flatten()).to_json().ok()
    }

    pub fn told(
        &self,
        message: &str,
    ) {
        let Some(answer) = understood(message) else {
            return;
        };
        let heard = self.with_view(|view, window, cx| view.hear(&answer, window, cx));
        if heard.is_none() {
            tracing::warn!("the window was gone or busy");
        }
    }

    fn with_view<Found>(
        &self,
        ask: impl FnOnce(&mut View, &mut Window, &mut Context<'_, View>) -> Found,
    ) -> Option<Found> {
        let answer = self.window.update(&mut self.app.clone(), |_, window, cx| {
            self.view.update(cx, |view, cx| ask(view, window, cx))
        });
        answer.ok()
    }
}

#[cfg(target_os = "ios")]
impl platform::Listener for Fingers {
    fn answer(
        &self,
        question: &str,
    ) -> Option<String> {
        self.asked(question)
    }

    fn hear(
        &self,
        message: &str,
    ) {
        self.told(message);
    }
}

fn understood(message: &str) -> Option<Answer> {
    let answer = Answer::from_json(message);
    answer
        .inspect_err(|error| tracing::error!(%error, "Swift said something unknown"))
        .ok()
}

fn swipe(gesture: Option<Gesture>) -> Request {
    Request::Swipe {
        begins: gesture.is_some(),
    }
}

fn touch(asked: &Answer) -> Option<Touch> {
    let Answer::FindSwipe {
        at,
        movement: Point { x, y },
        across,
        along,
    } = asked
    else {
        return None;
    };
    Some(Touch {
        x: at.x,
        movement: (*x, *y),
        across: reach(*across),
        along: reach(*along),
    })
}

fn reach(told: sheet::Reach) -> Reach {
    Reach {
        before: told.before,
        after: told.after,
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;
    use std::time::Duration;

    use gpui::{
        AppContext as _, Modifiers, TestAppContext, VisualTestContext, WindowOptions, point, px,
        size,
    };
    use webview::MockPlatform;

    use super::*;
    use crate::phone::boot::cover::Cover;
    use crate::phone::boot::look;
    use crate::phone::proof::test_support::web_view;

    const ACROSS: (f32, f32) = (0.0, 9.0);
    const ALONG: (f32, f32) = (1.0, 2.0);
    const TOUCH: &str = r#"{"kind":"findSwipe","at":{"x":200,"y":400},"movement":{"x":600,"y":20},"across":{"before":0,"after":0},"along":{"before":0,"after":0}}"#;

    fn told((before, after): (f32, f32)) -> sheet::Reach {
        sheet::Reach { before, after }
    }

    fn known((before, after): (f32, f32)) -> Reach {
        Reach { before, after }
    }

    fn in_place_of_the_cover(cx: &mut App) -> Fingers {
        look::dress(cx).expect("the design system installs");
        let cover = |window: &mut Window, cx: &mut App| cx.new(|_| Cover::new(window));
        let opened = cx.open_window(WindowOptions::default(), cover);
        let page = web_view(&Rc::new(MockPlatform::default()));
        Fingers::on(opened.unwrap().into(), page, cx).unwrap()
    }

    fn settle(cx: &mut VisualTestContext) {
        cx.run_until_parked();
        cx.executor().advance_clock(Duration::from_secs(5));
        cx.update(|window, _| window.refresh());
        cx.run_until_parked();
    }

    fn slid(
        phase: &str,
        travelled: f32,
    ) -> String {
        let place = r#""at":{"x":200,"y":400},"speed":{"x":0,"y":0}"#;
        format!(
            r#"{{"kind":"slide",{place},"travelled":{{"x":{travelled},"y":0}},"phase":"{phase}"}}"#
        )
    }

    #[test]
    fn a_swipe_begins_only_when_it_means_something() {
        let cases = [(Some(Gesture::Strip), true), (None, false)];
        for (gesture, begins) in cases {
            assert_eq!(swipe(gesture), Request::Swipe { begins });
        }
    }

    #[gpui::test]
    fn what_swift_says_reaches_the_view_that_took_the_cover_s_place(cx: &mut TestAppContext) {
        let fingers = cx.update(in_place_of_the_cover);
        let mut cx = VisualTestContext::from_window(fingers.window, cx);
        cx.simulate_resize(size(px(400.0), px(800.0)));
        settle(&mut cx);
        cx.simulate_click(point(px(200.0), px(400.0)), Modifiers::default());
        settle(&mut cx);
        let begins = fingers.asked(TOUCH);
        assert_eq!(begins.as_deref(), Some(r#"{"kind":"swipe","begins":true}"#));
        let before = cx.debug_bounds("page-Thread").expect("the thread's page");
        fingers.told(&slid("began", 0.0));
        fingers.told(&slid("moved", 100.0));
        cx.run_until_parked();
        let after = cx.debug_bounds("page-Thread").expect("the thread's page");
        assert!(after.origin.x > before.origin.x, "{before:?} {after:?}");
    }

    #[test]
    fn only_the_question_about_a_finger_has_a_touch() {
        let asked = Answer::FindSwipe {
            at: Point { x: 20.0, y: 400.0 },
            movement: Point { x: 300.0, y: 4.0 },
            across: told(ACROSS),
            along: told(ALONG),
        };
        let want = Touch {
            x: 20.0,
            movement: (300.0, 4.0),
            across: known(ACROSS),
            along: known(ALONG),
        };
        assert_eq!(touch(&asked), Some(want));
        assert_eq!(touch(&Answer::Leave), None);
    }
}
