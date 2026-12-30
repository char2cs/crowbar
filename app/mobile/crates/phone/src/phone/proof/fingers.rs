use gpui::{AnyWindowHandle, AsyncApp, Context, Window};
use platform::Listener;
use sheet::{Answer, Request};
use stage::Gesture;

use crate::phone::proof::touched::touch;
use crate::phone::proof::view::{View, moment};

pub(super) struct Fingers {
    pub(super) window: AnyWindowHandle,
    pub(super) app: AsyncApp,
}

impl Fingers {
    fn with_view<Answer>(
        &self,
        ask: impl FnOnce(&mut View, &mut Window, &mut Context<'_, View>) -> Answer,
    ) -> Option<Answer> {
        let window = self.window.downcast::<View>()?;
        window.update(&mut self.app.clone(), ask).ok()
    }
}

impl Listener for Fingers {
    fn answer(
        &self,
        question: &str,
    ) -> Option<String> {
        let touch = touch(&Answer::from_json(question).ok()?)?;
        let gesture = self.with_view(|view, window, cx| view.choose(touch, moment(window, cx)));
        swipe(gesture.flatten()).to_json().ok()
    }

    fn hear(
        &self,
        message: &str,
    ) {
        let answer = match Answer::from_json(message) {
            Ok(answer) => answer,
            Err(error) => return tracing::error!(%error, "Swift said something unknown"),
        };
        let heard = self.with_view(|view, window, cx| view.hear(&answer, window, cx));
        if heard.is_none() {
            tracing::warn!("the window was gone or busy");
        }
    }
}

fn swipe(gesture: Option<Gesture>) -> Request {
    Request::Swipe {
        begins: gesture.is_some(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_swipe_begins_only_when_it_means_something() {
        let cases = [(Some(Gesture::Strip), true), (None, false)];
        for (gesture, begins) in cases {
            assert_eq!(swipe(gesture), Request::Swipe { begins });
        }
    }
}
