use gpui::{
    App, Bounds, Pixels, Size, WindowBackgroundAppearance, WindowBounds, WindowDecorations,
    WindowKind, WindowOptions, point, px, size,
};

use crate::shell::shell_view::pips::WindowSpot;
use crate::shell::window::lifecycle::window_memory::{APP_ID, titlebar};

const PIP_SIZE: (f32, f32) = (520.0, 680.0);
const LEAST_SIZE: (f32, f32) = (360.0, 440.0);

#[cfg(target_os = "macos")]
const KIND: WindowKind = WindowKind::Floating;
#[cfg(not(target_os = "macos"))]
const KIND: WindowKind = WindowKind::Normal;

#[cfg(target_os = "linux")]
const CLIENT_FRAME_WHERE_THE_WINDOW_MANAGER_ADDS_BUTTONS: Option<WindowDecorations> =
    Some(WindowDecorations::Client);
#[cfg(not(target_os = "linux"))]
const CLIENT_FRAME_WHERE_THE_WINDOW_MANAGER_ADDS_BUTTONS: Option<WindowDecorations> = None;

pub(crate) fn pip_options(
    over: WindowSpot,
    cx: &App,
) -> WindowOptions {
    let (width, height) = PIP_SIZE;
    let (least_width, least_height) = LEAST_SIZE;
    let bounds = placed_over(over, size(px(width), px(height)), cx);
    WindowOptions {
        window_bounds: Some(WindowBounds::Windowed(bounds)),
        display_id: over.display,
        window_min_size: Some(size(px(least_width), px(least_height))),
        titlebar: Some(titlebar()),
        kind: KIND,
        is_minimizable: false,
        app_id: Some(APP_ID.to_owned()),
        window_background: WindowBackgroundAppearance::Transparent,
        window_decorations: CLIENT_FRAME_WHERE_THE_WINDOW_MANAGER_ADDS_BUTTONS,
        app_owns_titlebar_drag: true,
        ..WindowOptions::default()
    }
}

fn placed_over(
    over: WindowSpot,
    size: Size<Pixels>,
    cx: &App,
) -> Bounds<Pixels> {
    let centred = Bounds::centered_at(over.bounds.center(), size);
    let display = over.display.and_then(|id| cx.find_display(id));
    let display = display.or_else(|| cx.primary_display());
    display.map_or(centred, |display| kept_inside(centred, display.bounds()))
}

fn kept_inside(
    bounds: Bounds<Pixels>,
    area: Bounds<Pixels>,
) -> Bounds<Pixels> {
    let last = area.bottom_right() - point(bounds.size.width, bounds.size.height);
    Bounds {
        origin: bounds.origin.min(&last).max(&area.origin),
        ..bounds
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;

    fn spot(
        (x, y): (f32, f32),
        (width, height): (f32, f32),
    ) -> WindowSpot {
        WindowSpot {
            bounds: Bounds::new(point(px(x), px(y)), size(px(width), px(height))),
            display: None,
        }
    }

    fn opens_at(
        over: WindowSpot,
        cx: &mut TestAppContext,
    ) -> Bounds<Pixels> {
        let options = cx.update(|cx| pip_options(over, cx));
        options.window_bounds.expect("opening bounds").get_bounds()
    }

    #[gpui::test]
    fn a_pip_window_opens_centred_over_the_window_that_called_it(cx: &mut TestAppContext) {
        let over = spot((1000.0, 100.0), (700.0, 800.0));
        assert_eq!(opens_at(over, cx).center(), over.bounds.center());
    }

    #[gpui::test]
    fn a_pip_window_called_from_near_an_edge_stays_on_that_display(cx: &mut TestAppContext) {
        let display = cx.update(|cx| cx.primary_display().expect("a display").bounds());
        let cases = [(-300.0, -200.0), (1800.0, 900.0)];
        for at in cases {
            let opens = opens_at(spot(at, (400.0, 300.0)), cx);
            assert!(
                opens.origin.x >= display.origin.x && opens.origin.y >= display.origin.y,
                "{at:?}: {opens:?}"
            );
            assert!(
                opens.right() <= display.right() && opens.bottom() <= display.bottom(),
                "{at:?}: {opens:?}"
            );
        }
    }

    #[gpui::test]
    fn a_pip_window_floats_on_macos_and_cannot_be_minimized(cx: &mut TestAppContext) {
        let options = cx.update(|cx| pip_options(spot((0.0, 0.0), (800.0, 600.0)), cx));
        assert!(!options.is_minimizable, "close is its only button");
        let floats = matches!(options.kind, WindowKind::Floating);
        assert_eq!(floats, cfg!(target_os = "macos"), "{:?}", options.kind);
    }

    #[gpui::test]
    fn a_pip_window_cannot_be_shrunk_below_a_size_that_still_shows_its_tab(
        cx: &mut TestAppContext
    ) {
        let options = cx.update(|cx| pip_options(spot((0.0, 0.0), (800.0, 600.0)), cx));
        let least = options.window_min_size.expect("a minimum size");
        let opens = options
            .window_bounds
            .expect("opening bounds")
            .get_bounds()
            .size;
        assert!(least.width > px(0.0) && least.height > px(0.0), "{least:?}");
        assert!(
            least.width < opens.width && least.height < opens.height,
            "{least:?} within {opens:?}"
        );
    }

    #[gpui::test]
    fn a_linux_pip_window_draws_its_own_frame_so_the_manager_adds_no_buttons(
        cx: &mut TestAppContext
    ) {
        let options = cx.update(|cx| pip_options(spot((0.0, 0.0), (800.0, 600.0)), cx));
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
