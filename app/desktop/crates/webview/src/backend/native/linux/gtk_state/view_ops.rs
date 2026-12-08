use gtk::gdk;
use gtk::glib;
use gtk::glib::Cast as _;
use gtk::prelude::{GtkWindowExt as _, WidgetExt as _};
use webkit2gtk::{SettingsExt as _, SnapshotOptions, SnapshotRegion, WebViewExt as _};
use wry::WebViewExtUnix;

use crate::backend::native::linux::capture::snapshot_of;
use crate::backend::native::linux::gtk_state::GtkState;
use crate::backend::native::linux::gtk_state::page_focus;
use crate::backend::native::wry_builder::to_rect;
use crate::backend::view::view_capture::Captured;
use crate::error::Result;
use crate::view::Color;
use crate::view::Id;
use crate::view::Placement;
use crate::view::Snapshot;
use crate::view::Visibility;

const PAGE_CONSOLE: &str = "CROWBAR_PAGE_CONSOLE";

// PLATFORM: linux a WebKitGTK page here has no inspector; dev tooling (rig README) sends its console to stdout.
pub(super) fn write_console_when_asked(view: &wry::WebView) {
    if std::env::var_os(PAGE_CONSOLE).is_none() {
        return;
    }
    if let Some(settings) = webkit2gtk::WebViewExt::settings(&view.webview()) {
        settings.set_enable_write_console_messages_to_stdout(true);
    }
}

// PLATFORM: linux wry 0.53 hands WebKitGTK 8-bit channels as 0..1 doubles, so every colour but black reads as white; the view is coloured here instead.
pub(super) fn paint_background(
    view: &wry::WebView,
    color: Color,
) {
    let channel = |value: u8| f64::from(value) / f64::from(u8::MAX);
    view.webview().set_background_color(&gdk::RGBA::new(
        channel(color.red),
        channel(color.green),
        channel(color.blue),
        channel(color.alpha),
    ));
}

// PLATFORM: linux WebKit's script dialog holds the GTK focus inside the view, and grabbing the view would take its typing away.
fn grab_unless_within(view: &gtk::Widget) {
    let window = view
        .toplevel()
        .and_then(|top| top.downcast::<gtk::Window>().ok());
    let within = window
        .and_then(|window| window.focused_widget())
        .is_some_and(|focused| focused.is_ancestor(view));
    if within {
        return;
    }
    view.grab_focus();
}

fn picture_of(surface: std::result::Result<gtk::cairo::Surface, glib::Error>) -> Option<Snapshot> {
    surface
        .inspect_err(|error| tracing::debug!(%error, "WebKit drew no picture of the page"))
        .ok()
        .and_then(snapshot_of)
}

impl GtkState {
    pub(crate) fn place(
        &self,
        id: Id,
        placement: Placement,
    ) -> Result<()> {
        let live = self.live(id)?;
        let was = live.cut();
        live.place.place(&live.view, to_rect(placement.clip))?;
        live.opacity.set(placement.opacity);
        self.recut(live, was)
    }

    pub(crate) fn set_visibility(
        &self,
        id: Id,
        visibility: Visibility,
    ) -> Result<()> {
        let live = self.live(id)?;
        let was = live.cut();
        live.shown.set(visibility);
        self.recut(live, was)?;
        match visibility {
            Visibility::Hidden => Ok(live.view.set_visible(false)?),
            Visibility::Shown | Visibility::Covered => live.place.show(&live.view),
        }
    }

    pub(crate) fn set_background(
        &self,
        id: Id,
        color: Color,
    ) -> Result<()> {
        paint_background(&self.live(id)?.view, color);
        Ok(())
    }

    pub(crate) fn eval(
        &self,
        id: Id,
        script: &str,
    ) -> Result<()> {
        Ok(self.live(id)?.view.evaluate_script(script)?)
    }

    pub(crate) fn navigate(
        &self,
        id: Id,
        url: &str,
    ) -> Result<()> {
        Ok(self.live(id)?.view.load_url(url)?)
    }

    pub(crate) fn focus(
        &self,
        id: Id,
    ) -> Result<()> {
        let live = self.live(id)?;
        page_focus::give_keys(self.views.values(), live.page_window);
        grab_unless_within(live.view.webview().upcast_ref());
        // PLATFORM: linux X serves each client connection on its own, so GDK's queued map of the page window must reach the server before the focus request on ours.
        gdk::Display::default().iter().for_each(gdk::Display::sync);
        self.keyboard.give_to(live.page_window)?;
        self.follow_focus();
        Ok(())
    }

    pub(crate) fn focus_parent(
        &self,
        id: Id,
    ) -> Result<()> {
        let parent = self.live(id)?.parent.get();
        page_focus::give_keys(self.views.values(), parent);
        self.keyboard.give_to(parent)?;
        self.follow_focus();
        Ok(())
    }

    pub(crate) fn capture(
        &self,
        id: Id,
        done: Captured,
    ) {
        let page = match self.live(id) {
            Ok(live) => live.view.webview(),
            Err(error) => {
                tracing::debug!(%error, "a web view went before its picture was taken");
                return done(None);
            },
        };
        page.snapshot(
            SnapshotRegion::Visible,
            SnapshotOptions::NONE,
            None::<&gtk::gio::Cancellable>,
            move |surface| done(picture_of(surface)),
        );
    }
}

#[cfg(test)]
mod tests {
    use gtk::cairo::{Format, ImageSurface};

    use super::*;

    #[test]
    fn a_picture_is_read_from_the_surface_webkit_drew_and_none_when_it_drew_none() {
        let drawn = ImageSurface::create(Format::ARgb32, 2, 1).map(|surface| (*surface).clone());
        let refused = glib::Error::new(glib::FileError::Failed, "no page");
        let read = picture_of(Ok(drawn.unwrap()));
        assert_eq!(
            read.map(|shot| (shot.width, shot.height)),
            Some((2, 1)),
            "drawn"
        );
        assert_eq!(picture_of(Err(refused)), None, "refused");
    }
}
