use gpui::{App, Bounds, DisplayId, Pixels, Window};

#[derive(Debug, Clone, Copy)]
pub(crate) struct WindowSpot {
    pub(crate) bounds: Bounds<Pixels>,
    pub(crate) display: Option<DisplayId>,
}

impl WindowSpot {
    pub(crate) fn of(
        window: &Window,
        cx: &App,
    ) -> Self {
        Self {
            bounds: window.bounds(),
            display: window.display(cx).map(|display| display.id()),
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;

    #[gpui::test]
    fn a_window_s_spot_is_where_it_is_and_on_which_screen(cx: &mut TestAppContext) {
        let window = cx.add_empty_window();
        window.update(|window, cx| {
            let spot = WindowSpot::of(window, cx);
            assert_eq!(spot.bounds, window.bounds());
            let display = window.display(cx).map(|display| display.id());
            assert_eq!(spot.display, display);
        });
    }
}
