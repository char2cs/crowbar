use crate::backend::native::linux::gtk_platform::GtkPlatform;
use crate::backend::view_driver::page_control::PageControl;
use crate::backend::view_driver::view_capture::{Captured, Revealed, ViewCapture};
use crate::backend::view_driver::view_cutout::ViewCutout;
use crate::backend::view_driver::view_probe::ViewProbe;
use crate::error::Result;
use crate::hosted_page::view::Id;
use crate::hosted_page::view::{Bounds, Corners};

impl PageControl for GtkPlatform {
    fn eval(
        &self,
        id: Id,
        script: &str,
    ) -> Result<()> {
        let script = script.to_owned();
        self.post_logged("eval", move |state| state.eval(id, &script))
    }

    fn navigate(
        &self,
        id: Id,
        url: &str,
    ) -> Result<()> {
        let url = url.to_owned();
        self.post_logged("navigate", move |state| state.navigate(id, &url))
    }

    fn zoom(
        &self,
        id: Id,
        factor: f64,
    ) -> Result<()> {
        self.post_logged("zoom", move |state| {
            Ok(state.live(id)?.view.zoom(factor)?)
        })
    }
}

impl ViewProbe for GtkPlatform {
    fn ask(
        &self,
        id: Id,
        script: &str,
        reply: Box<dyn Fn(String) + Send>,
    ) -> Result<()> {
        let script = script.to_owned();
        self.post_logged("ask", move |state| state.ask(id, &script, reply))
    }
}

impl ViewCutout for GtkPlatform {
    fn set_cutout(
        &self,
        id: Id,
        hole: Option<Bounds>,
    ) -> Result<()> {
        self.post_logged("set_cutout", move |state| state.set_cutout(id, hole))
    }

    fn set_corners(
        &self,
        id: Id,
        corners: Corners,
    ) -> Result<()> {
        self.post_logged("set_corners", move |state| state.set_corners(id, corners))
    }
}

impl ViewCapture for GtkPlatform {
    fn capture(
        &self,
        id: Id,
        done: Captured,
    ) -> Result<()> {
        self.post(move |state| state.capture(id, done))
    }

    fn reveal(
        &self,
        id: Id,
        done: Revealed,
    ) -> Result<()> {
        self.post_logged("reveal", move |state| state.reveal(id, done))
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::error::Error;

    #[test]
    fn a_picture_and_a_reveal_are_queued_for_the_gtk_thread_and_refused_once_it_stopped() {
        let (jobs, inbox) = async_channel::unbounded();
        let platform = GtkPlatform {
            jobs,
            stopped: None,
        };
        let id = Id(4);
        assert!(platform.capture(id, Box::new(drop)).is_ok(), "capture");
        assert!(platform.reveal(id, Box::new(|| {})).is_ok(), "reveal");
        assert_eq!(inbox.len(), 2, "both wait for the GTK thread");
        drop(inbox);
        let refused = platform.capture(id, Box::new(drop));
        assert!(matches!(refused, Err(Error::HostStopped)), "{refused:?}");
    }

    #[test]
    fn a_question_is_queued_for_the_gtk_thread_and_refused_once_it_stopped() {
        let (jobs, inbox) = async_channel::unbounded();
        let platform = GtkPlatform {
            jobs,
            stopped: None,
        };
        assert!(platform.ask(Id(4), "1", Box::new(drop)).is_ok(), "asked");
        assert_eq!(inbox.len(), 1, "it waits for the GTK thread");
        drop(inbox);
        let refused = platform.ask(Id(4), "1", Box::new(drop));
        assert!(matches!(refused, Err(Error::HostStopped)), "{refused:?}");
    }
}
