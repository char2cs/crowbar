use std::sync::mpsc;
use std::time::Duration;

use crate::backend::native::linux::bounded_wait::wait_for;
use crate::backend::native::linux::create_reply::CreateReply;
use crate::backend::native::linux::gtk_platform::{GtkPlatform, log_failure};
use crate::backend::native::linux::gtk_state::GtkState;
use crate::backend::view::browsing_data::BrowsingData;
use crate::backend::view::view_focus::ViewFocus;
use crate::backend::view::view_layout::ViewLayout;
use crate::backend::view::view_lifecycle::ViewLifecycle;
use crate::backend::view::view_parent::ViewParent;
use crate::error::{Error, Result};
use crate::view::Color;
use crate::view::Config;
use crate::view::Id;
use crate::view::ParentWindow;
use crate::view::Placement;
use crate::view::Visibility;

const CREATE_PATIENCE: Duration = Duration::from_secs(5);

fn reply_with(
    reply: &mpsc::Sender<Result<()>>,
    outcome: Result<()>,
) {
    if reply.send(outcome).is_err() {
        tracing::debug!("nobody waits for the answer");
    }
}

fn settle_create(
    state: &mut GtkState,
    reply: CreateReply,
    created: Result<()>,
) {
    let Some(abandoned) = reply.send(created) else {
        return;
    };
    log_failure("destroy", state.destroy(abandoned));
}

impl ViewLifecycle for GtkPlatform {
    fn create(
        &self,
        id: Id,
        parent: ParentWindow,
        config: Config,
    ) -> Result<()> {
        let (reply, answer) = mpsc::channel();
        self.post(move |state| {
            let created = state.create(id, parent, &config);
            settle_create(state, CreateReply { reply, id }, created);
        })?;
        wait_for(&answer, CREATE_PATIENCE)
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
    use super::*;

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
