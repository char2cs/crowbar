use std::sync::Arc;

use gpui::{App, AsyncApp, Global};

pub(crate) type Report<T> = Arc<dyn Fn(T) + Send + Sync + 'static>;

pub(crate) fn channel<T: Send + 'static>() -> (Report<T>, async_channel::Receiver<T>) {
    let (sender, changes) = async_channel::unbounded();
    let report: Report<T> = Arc::new(move |change| {
        sender.try_send(change).unwrap_or_default();
    });
    (report, changes)
}

pub(crate) fn follow<T: 'static, G: Global>(
    changes: async_channel::Receiver<T>,
    global: fn(T) -> G,
    cx: &mut App,
) {
    cx.spawn(async move |cx| relay(&changes, global, cx).await)
        .detach();
}

async fn relay<T, G: Global>(
    changes: &async_channel::Receiver<T>,
    global: fn(T) -> G,
    cx: &mut AsyncApp,
) {
    while let Ok(change) = changes.recv().await {
        cx.update(|cx| apply(global(change), cx));
    }
}

fn apply<G: Global>(
    global: G,
    cx: &mut App,
) {
    cx.set_global(global);
    cx.refresh_windows();
}

pub(crate) fn ui_blink(blink: webview::CaretBlink) -> ui::CaretBlink {
    match blink {
        webview::CaretBlink::Steady => ui::CaretBlink::Steady,
        webview::CaretBlink::Every(phase) => ui::CaretBlink::Every(phase),
    }
}

pub(crate) fn ui_motion(preference: webview::MotionPreference) -> ui::Motion {
    match preference {
        webview::MotionPreference::Full => ui::Motion::default(),
        webview::MotionPreference::Reduced => ui::Motion::reduced(),
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::TestAppContext;

    use super::*;

    #[gpui::test]
    fn the_shell_caret_takes_each_blink_the_desktop_reports(cx: &mut TestAppContext) {
        let (report, changes) = channel();
        cx.update(|cx| follow(changes, ui_blink, cx));
        report(webview::CaretBlink::Steady);
        cx.run_until_parked();
        assert_eq!(
            cx.update(|cx| ui::CaretBlink::of(cx)),
            ui::CaretBlink::Steady
        );
        let phase = Duration::from_millis(400);
        report(webview::CaretBlink::Every(phase));
        cx.run_until_parked();
        assert_eq!(
            cx.update(|cx| ui::CaretBlink::of(cx)),
            ui::CaretBlink::Every(phase)
        );
    }

    #[gpui::test]
    fn the_shell_moves_only_as_much_as_the_desktop_allows(cx: &mut TestAppContext) {
        let (report, changes) = channel();
        cx.update(|cx| follow(changes, ui_motion, cx));
        for (told, moves) in [
            (webview::MotionPreference::Reduced, ui::Motion::reduced()),
            (webview::MotionPreference::Full, ui::Motion::default()),
        ] {
            report(told);
            cx.run_until_parked();
            assert_eq!(cx.update(|cx| ui::Motion::of(cx)), moves, "{told:?}");
        }
    }
}
