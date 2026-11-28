use std::fmt;

use objc2::MainThreadMarker;
use objc2::rc::Retained;
use objc2_app_kit::NSColorPanel;

use crate::macos::color_pick::{CHANNELS, ColorPick, Picked, color_of, detach};

/// The system colour panel, reporting each colour chosen in it while this lives.
///
/// Dropping it stops the reports and closes the panel.
pub struct ColorPanel {
    panel: Retained<NSColorPanel>,
    _target: Retained<ColorPick>,
}

impl ColorPanel {
    /// Shows the panel at the sRGB colour `initial` and calls `picked` with each sRGB choice.
    ///
    /// The system has one such panel, so drop the previous `ColorPanel` before opening another.
    /// Returns `None` off the main thread.
    #[must_use]
    pub fn open(
        initial: [u8; CHANNELS],
        picked: Picked,
    ) -> Option<Self> {
        let main_thread = MainThreadMarker::new()?;
        let panel = NSColorPanel::sharedColorPanel(main_thread);
        panel.setShowsAlpha(false);
        panel.setColor(&color_of(initial));
        let target = ColorPick::new(picked, main_thread);
        target.aim(&panel);
        panel.orderFront(None);
        Some(Self {
            panel,
            _target: target,
        })
    }
}

impl Drop for ColorPanel {
    fn drop(&mut self) {
        detach(&self.panel);
        self.panel.close();
    }
}

impl fmt::Debug for ColorPanel {
    fn fmt(
        &self,
        formatter: &mut fmt::Formatter<'_>,
    ) -> fmt::Result {
        formatter.debug_struct("ColorPanel").finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn no_panel_opens_off_the_main_thread() {
        assert!(ColorPanel::open([0, 0, 0], Box::new(|_| {})).is_none());
    }
}
