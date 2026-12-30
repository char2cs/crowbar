mod composer_commands;
mod layout_execute;
pub(crate) mod pane_commands;
pub(super) mod tab_commands;

use protocol::{PaneId, PaneState, Params};

use crate::ide::pane_group::narrow::Narrow;
use crate::ide::presentation::editor_view::EditorView;
use crate::identity::space_id::SpaceId;
use crate::identity::tab_id::TabId;
use crate::layout::tab::Tab;
use crate::layout::tab::pane_instance::PaneInstance;
use crate::layout::tree::edge::Edge;
use crate::layout::tree::geometry::rect::Rect;
use crate::layout::tree::half::Half;
use crate::layout::tree::placement::Placement;

#[derive(Debug, Clone, PartialEq)]
pub enum Command {
    AddTab {
        id: TabId,
        title: String,
        space: SpaceId,
    },
    CloseTab {
        tab: TabId,
    },
    RestoreTab {
        tab: Box<Tab>,
    },
    ActivateTab {
        tab: TabId,
    },
    FloatTab {
        tab: TabId,
    },
    DockTab {
        tab: TabId,
    },
    MoveTab {
        tab: TabId,
        to_index: usize,
    },
    PinTab {
        tab: TabId,
    },
    UnpinTab {
        tab: TabId,
    },
    RenameTab {
        tab: TabId,
        title: String,
    },
    OpenPane {
        tab: TabId,
        instance: PaneInstance,
        placement: Option<Placement>,
    },
    OpenPaneInGroup {
        instance: PaneInstance,
        onto: PaneId,
        index: Option<usize>,
    },
    OpenPaneBehind {
        instance: PaneInstance,
        onto: PaneId,
    },
    ReorderPane {
        pane: PaneId,
        index: usize,
    },
    ClosePane {
        pane: PaneId,
    },
    ClosePanes {
        panes: Vec<PaneId>,
    },
    PinPane {
        pane: PaneId,
    },
    UnpinPane {
        pane: PaneId,
    },
    FixPane {
        pane: PaneId,
    },
    UnfixPane {
        pane: PaneId,
    },
    SetEditorView {
        pane: PaneId,
        view: EditorView,
    },
    PlaceIde {
        pane: PaneId,
        edge: Edge,
        view: EditorView,
    },
    PeekIde {
        pane: PaneId,
        edge: Edge,
    },
    UnpeekIde {
        pane: PaneId,
    },
    ResizeChat {
        pane: PaneId,
        share: f32,
    },
    ShowIdeMenu {
        pane: PaneId,
    },
    SetIdeDefaults {
        pane: PaneId,
        page_share: Option<u8>,
        narrow: Option<Narrow>,
    },
    PreviewPane {
        pane: PaneId,
    },
    KeepPane {
        pane: PaneId,
    },
    FocusPane {
        pane: PaneId,
    },
    MovePane {
        pane: PaneId,
        placement: Placement,
    },
    MovePaneToTab {
        pane: PaneId,
        to: TabId,
        placement: Option<Placement>,
    },
    DetachPane {
        pane: PaneId,
        new_tab: TabId,
        title: String,
    },
    SwapPanes {
        a: PaneId,
        b: PaneId,
    },
    ResizeSplit {
        tab: TabId,
        path: Vec<Half>,
        bounds: Rect,
        first_extent: f32,
    },
    ResetSplit {
        tab: TabId,
        path: Vec<Half>,
    },
    AdoptSpace {
        tab: TabId,
        space: SpaceId,
    },
    SetPaneState {
        pane: PaneId,
        state: PaneState,
    },
    SetPaneParams {
        pane: PaneId,
        params: Params,
    },
    Compose {
        space: SpaceId,
        instance: PaneInstance,
    },
    Discard {
        pane: PaneId,
    },
    OpenComposed {
        pane: PaneId,
        tab: TabId,
        floating: bool,
    },
}

impl Command {
    #[must_use]
    pub fn is_structural(&self) -> bool {
        !matches!(
            self,
            Self::ActivateTab { .. }
                | Self::FloatTab { .. }
                | Self::DockTab { .. }
                | Self::FocusPane { .. }
                | Self::FixPane { .. }
                | Self::UnfixPane { .. }
                | Self::PreviewPane { .. }
                | Self::KeepPane { .. }
                | Self::ResizeSplit { .. }
                | Self::ResetSplit { .. }
                | Self::ResizeChat { .. }
                | Self::SetIdeDefaults { .. }
                | Self::PeekIde { .. }
                | Self::UnpeekIde { .. }
                | Self::SetPaneState { .. }
                | Self::SetPaneParams { .. }
                | Self::AdoptSpace { .. }
                | Self::Compose { .. }
                | Self::Discard { .. }
        )
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn instance(pane: &PaneId) -> PaneInstance {
        PaneInstance {
            pane_id: pane.clone(),
            type_id: protocol::PaneTypeId::new("core.chat").unwrap(),
            params: Params::default(),
            state: PaneState::default(),
        }
    }

    fn tab_commands() -> [Command; 8] {
        let tab = TabId(1);
        [
            Command::AddTab {
                id: tab,
                title: String::new(),
                space: SpaceId::default(),
            },
            Command::CloseTab { tab },
            Command::RestoreTab {
                tab: Box::new(Tab::new(tab, String::new(), SpaceId::default())),
            },
            Command::OpenComposed {
                pane: PaneId::new("a").unwrap(),
                tab,
                floating: false,
            },
            Command::MoveTab { tab, to_index: 0 },
            Command::PinTab { tab },
            Command::UnpinTab { tab },
            Command::RenameTab {
                tab,
                title: String::new(),
            },
        ]
    }

    fn pane_commands() -> Vec<Command> {
        let pane = PaneId::new("a").unwrap();
        let other = PaneId::new("b").unwrap();
        let tab = TabId(1);
        let placement = Placement {
            target: other.clone(),
            edge: Edge::Left,
        };
        let mut commands = group_commands(&pane, &other);
        commands.extend([
            Command::OpenPane {
                tab,
                instance: instance(&pane),
                placement: None,
            },
            Command::ClosePane { pane: pane.clone() },
            Command::ClosePanes {
                panes: vec![pane.clone()],
            },
            Command::PinPane { pane: pane.clone() },
            Command::UnpinPane { pane: pane.clone() },
            Command::MovePane {
                pane: pane.clone(),
                placement,
            },
            Command::MovePaneToTab {
                pane: pane.clone(),
                to: tab,
                placement: None,
            },
            Command::DetachPane {
                pane: pane.clone(),
                new_tab: tab,
                title: String::new(),
            },
            Command::SwapPanes { a: pane, b: other },
        ]);
        commands
    }

    fn group_commands(
        pane: &PaneId,
        other: &PaneId,
    ) -> Vec<Command> {
        vec![
            Command::OpenPaneInGroup {
                instance: instance(pane),
                onto: other.clone(),
                index: None,
            },
            Command::OpenPaneBehind {
                instance: instance(pane),
                onto: other.clone(),
            },
            Command::ReorderPane {
                pane: pane.clone(),
                index: 0,
            },
            Command::SetEditorView {
                pane: pane.clone(),
                view: EditorView::Open,
            },
            Command::ShowIdeMenu { pane: pane.clone() },
            Command::PlaceIde {
                pane: pane.clone(),
                edge: Edge::Top,
                view: EditorView::Open,
            },
        ]
    }

    fn view_only() -> [Command; 10] {
        let pane = PaneId::new("a").unwrap();
        let tab = TabId(1);
        [
            Command::ActivateTab { tab },
            Command::FloatTab { tab },
            Command::DockTab { tab },
            Command::FocusPane { pane: pane.clone() },
            Command::ResizeSplit {
                tab,
                path: Vec::new(),
                bounds: Rect {
                    x: 0.0,
                    y: 0.0,
                    width: 1.0,
                    height: 1.0,
                },
                first_extent: 0.5,
            },
            Command::ResetSplit {
                tab,
                path: Vec::new(),
            },
            Command::SetPaneState {
                pane: pane.clone(),
                state: PaneState::default(),
            },
            Command::SetPaneParams {
                pane: pane.clone(),
                params: Params::default(),
            },
            Command::Compose {
                space: SpaceId::default(),
                instance: instance(&pane),
            },
            Command::Discard { pane },
        ]
    }

    fn page_commands() -> [Command; 3] {
        let pane = PaneId::new("a").unwrap();
        [
            Command::FixPane { pane: pane.clone() },
            Command::UnfixPane { pane: pane.clone() },
            Command::SetIdeDefaults {
                pane,
                page_share: None,
                narrow: None,
            },
        ]
    }

    #[test]
    fn only_arrangement_changes_are_structural() {
        for command in tab_commands().into_iter().chain(pane_commands()) {
            assert!(command.is_structural(), "{command:?}");
        }
        for command in view_only().into_iter().chain(page_commands()) {
            assert!(!command.is_structural(), "{command:?}");
        }
    }
}
