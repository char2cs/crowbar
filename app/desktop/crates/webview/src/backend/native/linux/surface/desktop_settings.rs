use std::sync::Arc;
use std::time::Duration;

use gtk::prelude::*;
use platform::MotionPreference;

use crate::backend::desktop::caret_blink::{CaretBlink, CaretReport};
use crate::backend::desktop::color_scheme::ColorScheme;
use crate::backend::desktop::desktop_settings::DesktopSettings;
use crate::backend::desktop::motion_report::MotionReport;
use crate::backend::native::linux::gtk_platform::GtkPlatform;
use crate::error::Result;

const BLINK: &str = "gtk-cursor-blink";
const BLINK_TIME: &str = "gtk-cursor-blink-time";
const ANIMATIONS: &str = "gtk-enable-animations";
const PHASES_PER_CYCLE: u64 = 2;

impl DesktopSettings for GtkPlatform {
    fn follow_caret(
        &self,
        report: CaretReport,
    ) -> Result<()> {
        self.post(move |_| follow(&report))
    }

    fn follow_motion(
        &self,
        report: MotionReport,
    ) -> Result<()> {
        self.post(move |_| follow_animations(report))
    }

    fn draw_widgets_in(
        &self,
        scheme: ColorScheme,
    ) -> Result<()> {
        self.post(move |_| prefer(scheme))
    }
}

fn prefer(scheme: ColorScheme) {
    let Some(settings) = gtk::Settings::default() else {
        return;
    };
    let dark = scheme == ColorScheme::Dark;
    if settings.is_gtk_application_prefer_dark_theme() == dark {
        return;
    }
    settings.set_gtk_application_prefer_dark_theme(dark);
}

fn follow(report: &CaretReport) {
    let Some(settings) = gtk::Settings::default() else {
        return;
    };
    report(blink_of(&settings));
    for property in [BLINK, BLINK_TIME] {
        watch(&settings, property, Arc::clone(report));
    }
}

fn watch(
    settings: &gtk::Settings,
    property: &str,
    report: CaretReport,
) {
    settings.connect_notify_local(Some(property), move |settings, _| {
        report(blink_of(settings));
    });
}

pub(crate) fn follow_animations(report: MotionReport) {
    let Some(settings) = gtk::Settings::default() else {
        return;
    };
    report(motion_of(&settings));
    settings.connect_notify_local(Some(ANIMATIONS), move |settings, _| {
        report(motion_of(settings));
    });
}

fn motion_of(settings: &gtk::Settings) -> MotionPreference {
    if settings.is_gtk_enable_animations() {
        return MotionPreference::Full;
    }
    MotionPreference::Reduced
}

fn blink_of(settings: &gtk::Settings) -> CaretBlink {
    if !settings.is_gtk_cursor_blink() {
        return CaretBlink::Steady;
    }
    let cycle = u64::try_from(settings.gtk_cursor_blink_time()).unwrap_or_default();
    CaretBlink::Every(Duration::from_millis(cycle / PHASES_PER_CYCLE))
}

#[cfg(test)]
mod tests {
    use super::*;

    type Posts = fn(&GtkPlatform) -> Result<()>;

    const POSTED: [(&str, Posts); 3] = [
        ("the caret", |platform| {
            platform.follow_caret(Arc::new(|_| ()))
        }),
        ("motion", |platform| {
            platform.follow_motion(Arc::new(|_| ()))
        }),
        ("the widgets scheme", |platform| {
            platform.draw_widgets_in(ColorScheme::Dark)
        }),
    ];

    #[test]
    fn each_desktop_setting_is_posted_to_the_gtk_thread() {
        for (name, post) in POSTED {
            assert_one_job_is_posted(name, post);
        }
    }

    fn assert_one_job_is_posted(
        name: &str,
        post: Posts,
    ) {
        let (jobs, inbox) = async_channel::unbounded();
        let platform = GtkPlatform {
            jobs,
            stopped: None,
        };
        assert!(post(&platform).is_ok(), "{name}: posted");
        assert_eq!(inbox.len(), 1, "{name}: one job waits for the GTK thread");
    }
}
