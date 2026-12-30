use crate::error::Result;
use crate::ide::command::close_panes;
use crate::ide::command::fixed_commands;
use crate::ide::command::group_commands;
use crate::ide::command::pin_commands;
use crate::ide::command::preview_commands;
use crate::ide::command::view_commands;
use crate::layout::Layout;
use crate::layout::command::Command;
use crate::layout::command::composer_commands;
use crate::layout::command::pane_commands;
use crate::layout::command::tab_commands;
use crate::layout::tab::pane_instance::PaneInstance;

impl Layout {
    pub(crate) fn execute(
        &mut self,
        command: Command,
    ) -> Result<Vec<PaneInstance>> {
        if !command.is_structural() {
            return self.dispatch(command);
        }
        let mut next = self.clone();
        let removed = next.dispatch(command)?;
        next.keep_pinned_first();
        next.check_standing()?;
        *self = next;
        Ok(removed)
    }

    fn dispatch(
        &mut self,
        command: Command,
    ) -> Result<Vec<PaneInstance>> {
        match command {
            Command::AddTab { id, title, space } => {
                tab_commands::add(self, id, title, space).map(none_removed)
            },
            Command::CloseTab { tab } => tab_commands::close(self, tab),
            Command::RestoreTab { tab } => tab_commands::restore(self, *tab).map(none_removed),
            Command::ActivateTab { tab } => tab_commands::activate(self, tab).map(none_removed),
            Command::FloatTab { tab } => self.float(tab).map(none_removed),
            Command::DockTab { tab } => self.dock(tab).map(none_removed),
            Command::MoveTab { tab, to_index } => {
                tab_commands::move_to(self, tab, to_index).map(none_removed)
            },
            pinning @ (Command::PinTab { .. } | Command::UnpinTab { .. }) => {
                tab_commands::repin(self, &pinning).map(none_removed)
            },
            Command::RenameTab { tab, title } => {
                tab_commands::rename(self, tab, title).map(none_removed)
            },
            sizing @ (Command::ResizeSplit { .. } | Command::ResetSplit { .. }) => {
                tab_commands::size(self, sizing).map(none_removed)
            },
            Command::AdoptSpace { tab, space } => {
                tab_commands::adopt(self, tab, space).map(none_removed)
            },
            viewing @ (Command::SetEditorView { .. }
            | Command::PlaceIde { .. }
            | Command::PeekIde { .. }
            | Command::UnpeekIde { .. }
            | Command::ResizeChat { .. }
            | Command::ShowIdeMenu { .. }
            | Command::SetIdeDefaults { .. }) => {
                view_commands::execute(self, viewing).map(none_removed)
            },
            pane_command => self.execute_pane(pane_command),
        }
    }

    fn execute_pane(
        &mut self,
        command: Command,
    ) -> Result<Vec<PaneInstance>> {
        match command {
            Command::OpenPane {
                tab,
                instance,
                placement,
            } => pane_commands::open(self, tab, instance, placement).map(none_removed),
            grouping @ (Command::OpenPaneInGroup { .. }
            | Command::OpenPaneBehind { .. }
            | Command::ReorderPane { .. }) => {
                group_commands::execute(self, grouping).map(none_removed)
            },
            Command::ClosePane { pane } => pane_commands::close(self, &pane),
            Command::ClosePanes { panes } => close_panes::close_many(self, &panes),
            holding @ (Command::PinPane { .. }
            | Command::UnpinPane { .. }
            | Command::FixPane { .. }
            | Command::UnfixPane { .. }) => self.execute_hold(holding).map(none_removed),
            Command::FocusPane { pane } => pane_commands::focus(self, &pane).map(none_removed),
            moving => self.execute_move(moving),
        }
    }

    fn execute_move(
        &mut self,
        command: Command,
    ) -> Result<Vec<PaneInstance>> {
        match command {
            Command::MovePane { pane, placement } => {
                pane_commands::relocate(self, &pane, &placement).map(none_removed)
            },
            Command::MovePaneToTab {
                pane,
                to,
                placement,
            } => pane_commands::move_to_tab(self, &pane, to, placement).map(none_removed),
            Command::DetachPane {
                pane,
                new_tab,
                title,
            } => pane_commands::detach(self, &pane, new_tab, title).map(none_removed),
            Command::SwapPanes { a, b } => pane_commands::swap(self, &a, &b).map(none_removed),
            content @ (Command::SetPaneState { .. } | Command::SetPaneParams { .. }) => {
                pane_commands::set_content(self, content).map(none_removed)
            },
            marking @ (Command::PreviewPane { .. } | Command::KeepPane { .. }) => {
                preview_commands::execute(self, marking).map(none_removed)
            },
            composing => composer_commands::execute(self, composing).map(none_removed),
        }
    }
}

impl Layout {
    fn execute_hold(
        &mut self,
        command: Command,
    ) -> Result<()> {
        match command {
            Command::PinPane { pane } => pin_commands::pin(self, &pane),
            Command::UnpinPane { pane } => pin_commands::unpin(self, &pane),
            fixing => fixed_commands::execute(self, fixing),
        }
    }
}

fn none_removed(_: ()) -> Vec<PaneInstance> {
    Vec::new()
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::identity::tab_id::TabId;

    #[test]
    fn executing_add_then_close_returns_the_closed_tabs_panes() {
        let mut layout = Layout::default();
        let tab = TabId(1);
        layout
            .execute(Command::AddTab {
                id: tab,
                title: "t".into(),
                space: crate::identity::space_id::SpaceId::default(),
            })
            .unwrap();
        assert!(layout.tab(tab).is_some(), "tab added");
        let removed = layout.execute(Command::CloseTab { tab }).unwrap();
        assert!(removed.is_empty(), "an empty tab holds no panes");
        assert!(layout.tab(tab).is_none(), "tab closed");
    }
}
