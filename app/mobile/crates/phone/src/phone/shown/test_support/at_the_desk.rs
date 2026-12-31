use codeview::Workspace;
use gpui::{App, Context};

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::test_support::opened::Opened;

impl Opened {
    pub(crate) fn at_the_desk(
        &mut self,
        change: impl FnOnce(&mut Workspace, &mut Context<'_, Workspace>),
    ) {
        let desk = |view: &PhoneView, _: &App| view.work.desk.clone();
        let desk = self.ear.view.read_with(&self.window, desk);
        desk.update(&mut self.window, change);
        self.window.run_until_parked();
    }

    pub(crate) fn tabs(&self) -> usize {
        let tabs = |view: &PhoneView, cx: &App| {
            let layout = view.work.desk.read(cx).layout();
            let panes = layout.pane_ids().filter_map(|pane| layout.pane(&pane));
            panes.filter(|pane| !pane.type_id.is_chat()).count()
        };
        self.ear.view.read_with(&self.window, tabs)
    }

    pub(crate) fn desk_dialog(&mut self) -> Option<protocol::PaneId> {
        let desk = |view: &PhoneView, cx: &App| view.work.desk.read(cx).dialog();
        self.ear.view.read_with(&self.window, desk)
    }
}
