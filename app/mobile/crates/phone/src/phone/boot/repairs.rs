use gpui::{App, Window};
use objc2::MainThreadMarker;
use platform::UikitParent;
use webview::ParentWindow;

use crate::phone::boot::look;
use crate::phone::shown::lost_finger::let_go;

type Part<Parent> = (&'static str, fn(&Parent) -> bool);

const PARTS: [Part<UikitParent>; 5] = [
    ("the frame timer", |_| platform::finds_frame_timer()),
    ("the gestures", platform::finds_gestures),
    ("the touches", platform::finds_touches),
    ("the end of a frame", platform::finds_frame_end),
    ("the text field", |_| platform::finds_text_field()),
];

pub(super) fn repair(
    window: &Window,
    cx: &App,
) {
    let Some((parent, main_thread)) = drawn(window) else {
        return tracing::error!("GPUI's window has no view; no gesture can begin on it");
    };
    for missing in absent(PARTS, &parent) {
        tracing::error!("GPUI has changed: {missing} is not where the app looks for it");
    }
    platform::draw_at_full_rate();
    platform::allow_foreign_gestures(&parent);
    platform::tell_lost_touches(&parent, letting_go(window, cx), main_thread);
    platform::draw_in_step(&parent);
    platform::let_fields_choose_the_keyboard();
}

pub(super) fn lay_the_ground(
    window: &Window,
    cx: &App,
) {
    if let Some((parent, _)) = drawn(window) {
        platform::lay_ground(&parent, look::ground(cx));
    }
}

fn drawn(window: &Window) -> Option<(UikitParent, MainThreadMarker)> {
    let main_thread = MainThreadMarker::new()?;
    let parent = UikitParent::find(address(window)?, main_thread)?;
    Some((parent, main_thread))
}

fn letting_go(
    window: &Window,
    cx: &App,
) -> impl Fn(u64) + 'static {
    let (handle, app) = (window.window_handle(), cx.to_async());
    move |finger| {
        let let_go = handle.update(&mut app.clone(), |_, window, cx| let_go(finger, window, cx));
        let_go.unwrap_or_else(|error| tracing::error!(%error, "GPUI waits for a lost finger"));
    }
}

fn absent<Parent>(
    parts: impl IntoIterator<Item = Part<Parent>>,
    parent: &Parent,
) -> impl Iterator<Item = &'static str> {
    parts
        .into_iter()
        .filter(|(_, is_there)| !is_there(parent))
        .map(|(name, _)| name)
}

fn address(window: &Window) -> Option<usize> {
    let ParentWindow::UiKit(address) = ParentWindow::from_window(window).ok()? else {
        return None;
    };
    Some(address)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_what_is_missing_is_named() {
        let parts: [Part<()>; 2] = [("a timer", |()| true), ("a gesture", |()| false)];
        assert_eq!(absent(parts, &()).collect::<Vec<_>>(), ["a gesture"]);
    }
}
