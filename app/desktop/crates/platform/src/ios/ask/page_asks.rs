use objc2::rc::Retained;

use crate::intent::on_press::OnPress;
use crate::ios::ask::load_watch::LoadWatch;
use crate::ios::ask::on_load::OnLoad;
use crate::ios::ask::on_window::OnWindow;
use crate::ios::ask::tap_watch::TapWatch;
use crate::ios::ask::window_watch::WindowWatch;
use crate::ios::page::page_frame::PageFrame;

#[derive(Debug)]
pub struct PageAsks {
    _taps: Retained<TapWatch>,
    _windows: Retained<WindowWatch>,
    _loads: Retained<LoadWatch>,
}

impl PageAsks {
    #[must_use]
    pub fn of(
        frame: &PageFrame,
        on_press: OnPress,
        on_window: OnWindow,
        on_load: OnLoad,
    ) -> Option<Self> {
        let windows = WindowWatch::on(frame, on_window)?;
        let loads = LoadWatch::on(frame, on_load)?;
        Some(Self {
            _taps: TapWatch::on(frame, on_press),
            _windows: windows,
            _loads: loads,
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::ios::page::test_support::parentless;

    #[test]
    fn a_frame_without_a_page_asks_nothing() {
        let (parent, main_thread) = parentless();
        let frame = PageFrame::within(&parent, main_thread);
        let asks = PageAsks::of(
            &frame,
            OnPress::new(|| {}),
            OnWindow::new(drop),
            OnLoad::new(drop),
        );
        assert!(asks.is_none());
        assert!(
            frame
                .page
                .view()
                .gestureRecognizers()
                .is_none_or(|taps| taps.is_empty())
        );
    }
}
