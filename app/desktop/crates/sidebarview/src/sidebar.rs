mod act;
mod clock;
mod event;
mod layout;
mod open_chats;
mod open_row;
mod readout_room;
mod removal;
mod row_action;
pub(crate) mod scale;
mod separator;
mod surfaces;

pub(crate) use clock::Clock;
use clock::executor_clock;
pub use event::Event;
pub use readout_room::ReadoutRoom;
pub(crate) use row_action::{DragPoint, DragPress, FileGesture, RowAction, RowHandler};
pub(crate) use scale::{
    FOOT_HEIGHT, HEADER_HEIGHT, ICON_LARGE, ICON_MEDIUM, ICON_SMALL, ICON_TINY, INDENT_STEP,
    PEEK_INSET, READOUT_HEIGHT, ROW_HEIGHT, ROW_MARGIN_X, ROW_MARGIN_Y, SPACE_LG, SPACE_MD,
    SPACE_SM, SPACE_XL, SPACE_XS, TEXT_BODY, TEXT_CAPTION, TEXT_LARGE, TEXT_SMALL,
    TRAFFIC_LIGHT_INSET,
};

use std::collections::HashMap;
use std::rc::Rc;

use gpui::{
    AnyView, AppContext as _, Context, Entity, EventEmitter, FocusHandle, Subscription, Window,
};
use sidebar::{Mode, Panel, Preferences, Resizing, RowId, SpaceSwipe, WorkAtRisk};
use ui::{Glide, ToastQueue};

use crate::column::space_list::{SpaceList, tree_return};
use crate::column::space_slide::SpaceSlide;
use crate::overlays::Peek;
use crate::panels::DragState;
use crate::panels::Field;
use crate::panels::FileDragState;
use crate::panels::FileSearch;
use crate::panels::Folds;
use crate::panels::Listing;
use crate::panels::MergeDraft;
use crate::panels::RowBounds;
use crate::panels::Scrolls;
use crate::panels::SpaceDraft;
use crate::sidebar::open_chats::OpenChats;

pub struct Sidebar {
    pub(crate) data: Rc<dyn sidebar::Source>,
    pub(crate) sink: Rc<dyn sidebar::Sink>,
    pub(crate) content: AnyView,
    pub(crate) panel: Panel,
    pub(crate) resizing: Option<Resizing>,
    pub(crate) mode: Mode,
    pub(crate) tree: sidebar::Tree,
    pub(crate) folds: Folds,
    pub(crate) inline: Option<Field>,
    pub(crate) slide: SpaceSlide,
    pub(crate) swipe: SpaceSwipe,
    pub(crate) swipe_watch: Option<[Subscription; 2]>,
    pub(crate) listed: HashMap<Option<sidebar::HostId>, Listing>,
    pub(crate) listed_at: Option<u64>,
    pub(crate) peek: Peek,
    pub(crate) clock: Rc<dyn Clock>,
    pub(crate) scrolls: Scrolls,
    pub(crate) handle_focus: FocusHandle,
    pub(crate) files_focus: FocusHandle,
    pub(crate) settings_focus: FocusHandle,
    pub(crate) readout_room: ReadoutRoom,
    pub(crate) space: Option<SpaceDraft>,
    pub(crate) space_list: Option<SpaceList>,
    pub(crate) tree_return: Glide,
    pub(crate) merge: MergeDraft,
    pub(crate) search: Option<FileSearch>,
    pub(crate) toasts: Entity<ToastQueue>,
    pub(crate) drag: DragState,
    pub(crate) file_drag: FileDragState,
    pub(crate) row_bounds: RowBounds,
    pub(crate) open_chats: OpenChats,
    pub(crate) active_file: Option<String>,
    pub(crate) copied: Option<(String, sidebar::CopyNote)>,
}

impl EventEmitter<Event> for Sidebar {}

impl Sidebar {
    pub fn new(
        data: Rc<dyn sidebar::Source>,
        sink: Rc<dyn sidebar::Sink>,
        content: AnyView,
        setup: (Preferences, &mut Context<'_, Self>),
    ) -> Self {
        let (preferences, cx) = setup;
        let placement = Self::toast_placement(preferences.panel());
        let clock = executor_clock(cx.background_executor().clone());
        Self {
            data,
            sink,
            content,
            panel: preferences.panel(),
            mode: preferences.mode,
            tree: preferences.tree(),
            folds: Folds::default(),
            resizing: None,
            inline: None,
            slide: SpaceSlide::default(),
            swipe: SpaceSwipe::default(),
            swipe_watch: None,
            listed: HashMap::new(),
            listed_at: None,
            peek: Peek::new(Rc::clone(&clock)),
            clock,
            scrolls: Scrolls::default(),
            handle_focus: cx.focus_handle(),
            files_focus: cx.focus_handle(),
            settings_focus: cx.focus_handle(),
            readout_room: ReadoutRoom::Unused,
            space: None,
            space_list: None,
            tree_return: tree_return(),
            merge: MergeDraft::new(cx, Self::commit_changes),
            search: None,
            toasts: cx.new(|_| ToastQueue::new(placement)),
            drag: DragState::default(),
            file_drag: FileDragState::default(),
            row_bounds: RowBounds::default(),
            open_chats: OpenChats::default(),
            active_file: None,
            copied: None,
        }
    }

    pub fn preferences(&self) -> Preferences {
        Preferences::of(self.panel, self.mode, &self.tree)
    }

    pub fn toggle(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.panel.toggle();
        self.peek.slide_to(0.0, ui::Motion::of(cx));
        self.track_peek(window.mouse_position(), window, cx);
        self.changed(cx);
    }

    pub fn ask_to_discard(
        &mut self,
        refused: (&RowId, Vec<WorkAtRisk>),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let (row, at_risk) = refused;
        self.tree.ask_to_discard(row, at_risk);
        self.ask_confirmation(window, cx);
        cx.notify();
    }

    pub fn set_mode(
        &mut self,
        mode: Mode,
        cx: &mut Context<'_, Self>,
    ) {
        if !mode.is_available(self.data.focus()) {
            return;
        }
        self.mode = mode;
        self.changed(cx);
    }

    pub fn choose_mode(
        &mut self,
        mode: Mode,
        cx: &mut Context<'_, Self>,
    ) {
        if mode.is_available(self.data.focus()) {
            self.close_space_list(cx);
        }
        self.set_mode(mode, cx);
    }

    pub(crate) fn toggle_fold(
        &mut self,
        id: &RowId,
        cx: &mut Context<'_, Self>,
    ) {
        self.tree.toggle_fold(id);
        self.changed(cx);
    }

    pub fn dock_to(
        &mut self,
        side: sidebar::DockSide,
        cx: &mut Context<'_, Self>,
    ) {
        self.panel.dock_to(side);
        self.changed(cx);
    }

    pub fn set_readout_room(
        &mut self,
        room: ReadoutRoom,
        cx: &mut Context<'_, Self>,
    ) {
        self.readout_room = room;
        cx.notify();
    }

    pub fn set_open_chats(
        &mut self,
        chats: impl IntoIterator<Item = RowId>,
        cx: &mut Context<'_, Self>,
    ) {
        if self.open_chats.replace(chats.into_iter().collect()) {
            cx.notify();
        }
    }

    pub(crate) fn changed(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        let placement = Self::toast_placement(self.panel);
        self.toasts
            .update(cx, |queue, cx| queue.set_placement(placement, cx));
        cx.emit(Event::PreferencesChanged);
        cx.notify();
    }
}

impl std::fmt::Debug for Sidebar {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("Sidebar")
            .field("panel", &self.panel)
            .field("mode", &self.mode)
            .finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use sidebar::{Confirmation, DockSide, Intent};

    use crate::test_support::prelude::*;

    fn bump(counter: &Rc<std::cell::Cell<u32>>) {
        counter.set(counter.get() + 1);
    }

    #[gpui::test]
    fn changes_to_the_geometry_are_reported_as_preferences(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        let events = Rc::new(std::cell::Cell::new(0));
        let seen = Rc::clone(&events);
        let _subscription =
            cx.update(|_, cx| cx.subscribe(&sidebar, move |_, _: &Event, _| bump(&seen)));
        sidebar.update(cx, |this, cx| this.dock_to(DockSide::Right, cx));
        assert_eq!(events.get(), 1);
        assert_eq!(
            sidebar.read_with(cx, |this, _| this.preferences().side),
            DockSide::Right
        );
    }

    #[gpui::test]
    fn a_refused_removal_asks_again_naming_the_loss(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        let risk = WorkAtRisk {
            branch: "b".into(),
            uncommitted_files: 2,
            unmerged_commits: 0,
        };
        sidebar.update_in(cx, |this, window, cx| {
            this.apply(Intent::RequestRemoval(RowId::from("chat")), window, cx);
            this.ask_to_discard((&RowId::from("chat"), vec![risk]), window, cx);
        });
        let title = sidebar.read_with(cx, |this, _| {
            this.tree.removals().confirmation().map(Confirmation::title)
        });
        assert!(title.is_some_and(|text| text.ends_with("and lose work?")));
    }

    #[gpui::test]
    fn toggling_twice_restores_the_sidebar(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        let before = sidebar.read_with(cx, |this, _| this.panel.visibility());
        sidebar.update_in(cx, |this, window, cx| {
            this.toggle(window, cx);
            this.toggle(window, cx);
        });
        assert_eq!(
            sidebar.read_with(cx, |this, _| this.panel.visibility()),
            before
        );
    }
}
