use std::sync::mpsc;
use std::time::Duration;

use crate::backend::native::linux::gtk_platform::GtkPlatform;
use crate::backend::native::linux::gtk_state::GtkState;
use crate::backend::native::linux::surface::bounded_wait::wait_for;
use crate::backend::native::linux::surface::failed_create::report_failed_create;
use crate::backend::view_driver::browsing_data::BrowsingData;
use crate::backend::view_driver::view_focus::ViewFocus;
use crate::backend::view_driver::view_layout::ViewLayout;
use crate::backend::view_driver::view_lifecycle::ViewLifecycle;
use crate::backend::view_driver::view_parent::ViewParent;
use crate::error::{Error, Result};
use crate::hosted_page::view::Color;
use crate::hosted_page::view::Config;
use crate::hosted_page::view::Id;
use crate::hosted_page::view::ParentWindow;
use crate::hosted_page::view::Placement;
use crate::hosted_page::view::Visibility;

const CREATE_PATIENCE: Duration = Duration::from_secs(5);

fn reply_with(
    reply: &mpsc::Sender<Result<()>>,
    outcome: Result<()>,
) {
    if reply.send(outcome).is_err() {
        tracing::debug!("nobody waits for the answer");
    }
}

impl ViewLifecycle for GtkPlatform {
    fn create(
        &self,
        id: Id,
        parent: ParentWindow,
        config: Config,
    ) -> Result<()> {
        self.post(move |state| {
            let created = state.create(id, parent, &config);
            report_failed_create(config.on_page, created);
        })
    }

    fn destroy(
        &self,
        id: Id,
    ) -> Result<()> {
        self.post_logged("destroy", move |state| state.destroy(id))
    }

    fn settle(&self) -> Result<()> {
        let (reply, answer) = mpsc::channel();
        self.post(move |_| reply_with(&reply, Ok(())))?;
        wait_for(&answer, CREATE_PATIENCE)
    }
}

impl ViewParent for GtkPlatform {
    fn reparent(
        &self,
        id: Id,
        parent: ParentWindow,
    ) -> Result<()> {
        let ParentWindow::X11(window) = parent else {
            return Err(Error::UnsupportedParent("a Linux host needs an X11 window"));
        };
        let (reply, answer) = mpsc::channel();
        self.post(move |state| reply_with(&reply, state.reparent(id, window)))?;
        wait_for(&answer, CREATE_PATIENCE)
    }
}

impl ViewLayout for GtkPlatform {
    fn place(
        &self,
        id: Id,
        placement: Placement,
    ) -> Result<()> {
        self.post_logged("place", move |state| state.place(id, placement))
    }

    fn set_visibility(
        &self,
        id: Id,
        visibility: Visibility,
    ) -> Result<()> {
        self.post_logged("set_visibility", move |state| {
            state.set_visibility(id, visibility)
        })
    }

    fn set_background(
        &self,
        id: Id,
        color: Color,
    ) -> Result<()> {
        self.post_logged("set_background", move |state| {
            state.set_background(id, color)
        })
    }
}

impl ViewFocus for GtkPlatform {
    fn focus(
        &self,
        id: Id,
    ) -> Result<()> {
        self.post_logged("focus", move |state| state.focus(id))
    }

    fn focus_parent(
        &self,
        id: Id,
    ) -> Result<()> {
        self.post_logged("focus_parent", move |state| state.focus_parent(id))
    }
}

impl BrowsingData for GtkPlatform {
    fn clear_browsing_data(&self) -> Result<()> {
        self.post_logged("clear_browsing_data", GtkState::clear_browsing_data)
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use super::*;
    use crate::hosted_page::view::{Bounds, Kind, PageHandler};

    fn config(on_page: Option<PageHandler>) -> Config {
        let bounds = Bounds {
            x: 0.0,
            y: 0.0,
            width: 1.0,
            height: 1.0,
        };
        Config {
            url: "crowbar://local/".into(),
            bounds,
            kind: Kind::Core,
            visibility: Visibility::Hidden,
            background: None,
            initialization_script: None,
            on_ipc: Arc::new(|_| {}),
            on_page,
        }
    }

    #[test]
    fn creating_a_view_returns_before_the_platform_thread_answers() {
        let (jobs, inbox) = async_channel::unbounded();
        let platform = GtkPlatform {
            jobs,
            stopped: None,
        };
        let started = std::time::Instant::now();
        let created = platform.create(Id(1), ParentWindow::X11(1), config(None));
        assert!(created.is_ok(), "{created:?}");
        assert!(started.elapsed() < CREATE_PATIENCE, "create waited");
        assert_eq!(
            inbox.len(),
            1,
            "the creation is queued for the platform thread"
        );
    }

    #[test]
    fn requests_for_unknown_views_are_posted_not_answered_with_errors() {
        let (jobs, _inbox) = async_channel::unbounded();
        let platform = GtkPlatform {
            jobs,
            stopped: None,
        };
        let id = Id(9);
        assert!(
            platform.set_visibility(id, Visibility::Hidden).is_ok(),
            "visibility"
        );
        assert!(platform.focus(id).is_ok(), "focus");
        assert!(platform.destroy(id).is_ok(), "destroy");
    }
}
