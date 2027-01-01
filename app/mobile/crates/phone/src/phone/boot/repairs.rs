use gpui::Window;
use objc2::MainThreadMarker;
use platform::UikitParent;
use webview::ParentWindow;

type Part<Parent> = (&'static str, fn(&Parent) -> bool);

const PARTS: [Part<UikitParent>; 4] = [
    ("the frame timer", |_| platform::finds_frame_timer()),
    ("the gestures", platform::finds_gestures),
    ("the end of a frame", platform::finds_frame_end),
    ("the text field", |_| platform::finds_text_field()),
];

pub(super) fn repair(window: &Window) {
    let parent = MainThreadMarker::new()
        .zip(address(window))
        .and_then(|(main_thread, address)| UikitParent::find(address, main_thread));
    let Some(parent) = parent else {
        return tracing::error!("GPUI's window has no view; no gesture can begin on it");
    };
    for missing in absent(PARTS, &parent) {
        tracing::error!("GPUI has changed: {missing} is not where the app looks for it");
    }
    platform::draw_at_full_rate();
    platform::allow_foreign_gestures(&parent);
    platform::draw_in_step(&parent);
    platform::log_touches(&parent);
    platform::let_fields_choose_the_keyboard();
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
