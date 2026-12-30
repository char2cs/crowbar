use gpui::Window;
use objc2::MainThreadMarker;
use platform::UikitParent;
use webview::ParentWindow;

type Part = (&'static str, fn() -> bool);

const PARTS: [Part; 3] = [
    ("the frame timer", platform::finds_frame_timer),
    ("the gestures", platform::finds_gestures),
    ("the end of a frame", platform::finds_frame_end),
];

pub(super) fn repair_the_app() {
    platform::draw_at_full_rate();
    platform::allow_foreign_gestures();
    for missing in absent(PARTS) {
        tracing::error!("GPUI has changed: {missing} is not where the app looks for it");
    }
}

pub(super) fn repair_the_window(window: &Window) {
    let parent = MainThreadMarker::new()
        .zip(address(window))
        .and_then(|(main_thread, address)| UikitParent::find(address, main_thread));
    let Some(parent) = parent else {
        return tracing::error!("GPUI's window has no view; pages will trail behind it");
    };
    platform::draw_in_step(&parent);
}

fn absent(parts: impl IntoIterator<Item = Part>) -> impl Iterator<Item = &'static str> {
    parts
        .into_iter()
        .filter(|(_, is_there)| !is_there())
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
        let parts: [Part; 2] = [("a timer", || true), ("a gesture", || false)];
        assert_eq!(absent(parts).collect::<Vec<_>>(), ["a gesture"]);
    }
}
