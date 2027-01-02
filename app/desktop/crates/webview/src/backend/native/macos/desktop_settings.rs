use std::time::Duration;

use platform::Frost;

use crate::backend::desktop::caret_blink::{CaretBlink, CaretReport};
use crate::backend::desktop::color_scheme::ColorScheme;
use crate::backend::desktop::desktop_settings::DesktopSettings;
use crate::backend::desktop::motion_report::MotionReport;
use crate::backend::native::macos::appkit_platform::AppkitPlatform;
use crate::error::Result;

const APPKIT_PHASE: Duration = Duration::from_millis(567);

fn appkit_blink() -> CaretBlink {
    CaretBlink::Every(APPKIT_PHASE)
}

fn tone_of(scheme: ColorScheme) -> Frost {
    match scheme {
        ColorScheme::Light => Frost::Light,
        ColorScheme::Dark => Frost::Dark,
    }
}

impl AppkitPlatform {
    pub(crate) fn widget_tone(&self) -> Option<Frost> {
        self.widget_scheme.get().map(tone_of)
    }
}

impl DesktopSettings for AppkitPlatform {
    fn follow_caret(
        &self,
        report: CaretReport,
    ) -> Result<()> {
        report(appkit_blink());
        Ok(())
    }

    fn follow_motion(
        &self,
        report: MotionReport,
    ) -> Result<()> {
        platform::follow_motion(move |preference| report(preference));
        Ok(())
    }

    fn draw_widgets_in(
        &self,
        scheme: ColorScheme,
    ) -> Result<()> {
        self.widget_scheme.set(Some(scheme));
        for page in self.views.borrow().values() {
            page.clip.wear(tone_of(scheme));
        }
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn menus_and_pages_wear_the_widget_scheme() {
        let cases = [
            (ColorScheme::Light, Frost::Light),
            (ColorScheme::Dark, Frost::Dark),
        ];
        for (scheme, tone) in cases {
            assert_eq!(tone_of(scheme), tone, "{scheme:?}");
        }
    }

    #[test]
    fn appkit_fields_blink_at_the_system_default() {
        assert_eq!(appkit_blink(), CaretBlink::Every(APPKIT_PHASE));
    }
}
