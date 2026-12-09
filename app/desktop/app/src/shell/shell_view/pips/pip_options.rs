use gpui::{
    App, Bounds, WindowBackgroundAppearance, WindowBounds, WindowDecorations, WindowKind,
    WindowOptions, px, size,
};

use crate::shell::window::window_memory::{APP_ID, titlebar};

const PIP_SIZE: (f32, f32) = (520.0, 680.0);

#[cfg(target_os = "macos")]
const KIND: WindowKind = WindowKind::Floating;
#[cfg(not(target_os = "macos"))]
const KIND: WindowKind = WindowKind::Normal;

// PLATFORM: linux window managers draw minimize and maximize whatever the hints say, so the frame is the app's.
#[cfg(target_os = "linux")]
const DECORATIONS: Option<WindowDecorations> = Some(WindowDecorations::Client);
#[cfg(not(target_os = "linux"))]
const DECORATIONS: Option<WindowDecorations> = None;

pub(crate) fn pip_options(cx: &App) -> WindowOptions {
    let (width, height) = PIP_SIZE;
    let bounds = Bounds::centered(None, size(px(width), px(height)), cx);
    WindowOptions {
        window_bounds: Some(WindowBounds::Windowed(bounds)),
        titlebar: Some(titlebar()),
        kind: KIND,
        is_minimizable: false,
        app_id: Some(APP_ID.to_owned()),
        window_background: WindowBackgroundAppearance::Transparent,
        window_decorations: DECORATIONS,
        app_owns_titlebar_drag: true,
        ..WindowOptions::default()
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;

    #[gpui::test]
    fn a_pip_window_floats_on_macos_and_cannot_be_minimized(cx: &mut TestAppContext) {
        let options = cx.update(|cx| pip_options(cx));
        assert!(!options.is_minimizable, "close is its only button");
        let floats = matches!(options.kind, WindowKind::Floating);
        assert_eq!(floats, cfg!(target_os = "macos"), "{:?}", options.kind);
    }

    #[gpui::test]
    fn a_linux_pip_window_draws_its_own_frame_so_the_manager_adds_no_buttons(
        cx: &mut TestAppContext
    ) {
        let options = cx.update(|cx| pip_options(cx));
        let own = matches!(options.window_decorations, Some(WindowDecorations::Client));
        assert_eq!(
            own,
            cfg!(target_os = "linux"),
            "{:?}",
            options.window_decorations
        );
        let clear = options.window_background == WindowBackgroundAppearance::Transparent;
        assert!(clear, "the frame's shadow shows what is behind it");
    }
}
