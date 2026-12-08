use gpui::{App, Bounds, WindowBounds, WindowKind, WindowOptions, px, size};

use crate::shell::window::window_memory::{APP_ID, background, titlebar};

const PIP_SIZE: (f32, f32) = (520.0, 680.0);

#[cfg(target_os = "macos")]
const KIND: WindowKind = WindowKind::Floating;
#[cfg(not(target_os = "macos"))]
const KIND: WindowKind = WindowKind::Normal;

pub(crate) fn pip_options(cx: &App) -> WindowOptions {
    let (width, height) = PIP_SIZE;
    let bounds = Bounds::centered(None, size(px(width), px(height)), cx);
    WindowOptions {
        window_bounds: Some(WindowBounds::Windowed(bounds)),
        titlebar: Some(titlebar()),
        kind: KIND,
        is_minimizable: false,
        app_id: Some(APP_ID.to_owned()),
        window_background: background(),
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
}
