mod clock;
mod event;
pub(crate) mod geometry;
mod readout_room;
mod row;
mod subtitle_ticks;

pub use clock::Clock;
pub use event::Event;
pub(crate) use geometry::scale::{
    FOOT_HEIGHT, HEADER_HEIGHT, ICON_LARGE, ICON_MEDIUM, ICON_SMALL, ICON_TINY, INDENT_STEP,
    PEEK_INSET, RAIL_WIDTH, READOUT_HEIGHT, REASON_LINE, ROW_HEIGHT, ROW_MARGIN_X, ROW_MARGIN_Y,
    SCALED_BODY, SCALED_LARGE, SCALED_SMALL, SPACE_LG, SPACE_MD, SPACE_SM, SPACE_XL, SPACE_XS,
    TRAFFIC_LIGHT_INSET, reason_height, row_height, row_pitch,
};
use geometry::window_grip::WindowGrip;
pub(crate) use geometry::window_grip::claim_press;
pub use readout_room::ReadoutRoom;
pub(crate) use row::{DragPoint, DragPress, FileGesture, RowAction, RowHandler};

use std::collections::HashMap;
use std::rc::Rc;

use gpui::{AnyView, App, Context, Entity, EventEmitter, FocusHandle, Subscription, Window};
use sidebar::{Mode, OverviewGesture, Panel, Preferences, Resizing, RowId, Scope, SpaceSwipe};
use ui::ToastQueue;

use crate::chrome::Peek;
use crate::column::overview::Overview;
use crate::column::space::space_slide::SpaceSlide;
use crate::panels::DragState;
use crate::panels::Field;
use crate::panels::FileDragState;
use crate::panels::FileSearch;
use crate::panels::HeldLists;
use crate::panels::Listing;
use crate::panels::PanelBounds;
use crate::panels::RowBounds;
use crate::panels::Scrolls;
use crate::panels::SpaceDraft;

type Reopenable = Rc<dyn Fn(&App) -> bool>;
type Setup<'a, 'b> = (
    Scope,
    Preferences,
    Rc<dyn Clock>,
    &'a mut Context<'b, Sidebar>,
);
pub type Wiring = (Rc<dyn sidebar::Source>, Rc<dyn sidebar::Sink>, AnyView);

pub struct Sidebar {
    pub(crate) data: Rc<dyn sidebar::Source>,
    pub(crate) sink: Rc<dyn sidebar::Sink>,
    pub(crate) content: AnyView,
    pub(crate) scope: Scope,
    pub(crate) panel: Panel,
    pub(crate) resizing: Option<Resizing>,
    pub(crate) grip: WindowGrip,
    pub(crate) mode: Mode,
    pub(crate) tree: sidebar::Tree,
    pub(crate) inline: Option<Field>,
    pub(crate) slide: SpaceSlide,
    pub(crate) swipe: SpaceSwipe,
    pub(crate) pull: OverviewGesture,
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
    pub(crate) overview: Option<Overview>,
    pub(crate) panel_bounds: PanelBounds,
    pub(crate) search: Option<FileSearch>,
    pub(crate) toasts: Entity<ToastQueue>,
    pub(crate) drag: DragState,
    pub(crate) file_drag: FileDragState,
    pub(crate) row_bounds: RowBounds,
    pub(crate) lists: HeldLists,
    pub(crate) active_file: Option<String>,
    pub(crate) copied: Option<(String, sidebar::CopyNote)>,
    pub(crate) reopenable: Reopenable,
}

impl EventEmitter<Event> for Sidebar {}

impl Sidebar {
    pub fn new(
        wiring: Wiring,
        setup: Setup<'_, '_>,
    ) -> Self {
        let (scope, preferences, clock, cx) = setup;
        Self {
            data: wiring.0,
            sink: wiring.1,
            content: wiring.2,
            scope,
            panel: preferences.panel(),
            tree: preferences.tree(),
            mode: preferences.mode.clone(),
            resizing: None,
            grip: WindowGrip::default(),
            inline: None,
            slide: SpaceSlide::default(),
            swipe: SpaceSwipe::default(),
            pull: OverviewGesture::default(),
            swipe_watch: None,
            listed: HashMap::new(),
            listed_at: None,
            lists: HeldLists::new(Self::start_subtitles(&clock, cx)),
            peek: Peek::new(Rc::clone(&clock)),
            clock,
            scrolls: Scrolls::default(),
            handle_focus: cx.focus_handle(),
            files_focus: cx.focus_handle(),
            settings_focus: cx.focus_handle(),
            readout_room: ReadoutRoom::Unused,
            space: None,
            overview: None,
            panel_bounds: PanelBounds::default(),
            search: None,
            toasts: Self::toast_column(preferences.panel(), cx),
            drag: DragState::default(),
            file_drag: FileDragState::default(),
            row_bounds: RowBounds::default(),
            active_file: None,
            copied: None,
            reopenable: Rc::new(|_| false),
        }
    }

    pub fn ask_reopenable(
        &mut self,
        reopenable: Reopenable,
    ) {
        self.reopenable = reopenable;
    }

    pub fn preferences(&self) -> Preferences {
        Preferences::of(self.panel, self.mode.clone(), &self.tree)
    }

    pub fn toggle(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.panel.toggle();
        self.peek.slide_to(0.0, ui::Motion::of(cx));
        self.track_peek(window.mouse_position(), window, cx);
        self.panel_changed(cx);
    }

    fn is_available(
        &self,
        mode: &Mode,
    ) -> bool {
        let panels = self.data.extension_panels();
        self.scope.is_available(mode, (self.data.focus(), &panels))
    }

    pub fn set_mode(
        &mut self,
        mode: Mode,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.is_available(&mode) {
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
        if self.is_available(&mode) {
            self.close_overview(cx);
        }
        self.set_mode(mode, cx);
    }

    pub(crate) fn toggle_fold(
        &mut self,
        id: &RowId,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((_, row)) = self.listed_row_anywhere(id) else {
            return;
        };
        self.tree.toggle_fold(&row);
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

    pub(crate) fn changed(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        let placement = Self::toast_placement(self.panel);
        self.toasts
            .update(cx, |queue, cx| queue.set_placement(placement, cx));
        if self.scope.is_window_wide() {
            cx.emit(Event::PreferencesChanged);
        }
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
            .field("scope", &self.scope)
            .field("mode", &self.mode)
            .finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use sidebar::{DockSide, Visibility};

    use crate::test_support::prelude::*;

    fn bump(counter: &Rc<std::cell::Cell<u32>>) {
        counter.set(counter.get() + 1);
    }

    fn count_saves(
        sidebar: &Entity<Sidebar>,
        counter: &Rc<std::cell::Cell<u32>>,
        cx: &mut App,
    ) -> Subscription {
        let seen = Rc::clone(counter);
        cx.subscribe(sidebar, move |_, event: &Event, _| {
            let saves = u32::from(matches!(event, Event::PreferencesChanged));
            seen.set(seen.get() + saves);
        })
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
    #[gpui::test]
    fn a_chat_sidebar_starts_closed_on_files_and_keeps_its_preferences_to_itself(
        cx: &mut TestAppContext
    ) {
        let (_, sidebar, cx) = open_chat(cx, with_changes_panel(DemoShell::reference()));
        let events = Rc::new(std::cell::Cell::new(0));
        let _subscription = cx.update(|_, cx| count_saves(&sidebar, &events, cx));
        let first = sidebar.read_with(cx, |this, _| this.preferences());
        assert_eq!(
            (first.visibility, first.mode),
            (Visibility::Closed, Mode::Files)
        );
        sidebar.update_in(cx, |this, window, cx| {
            this.toggle(window, cx);
            this.set_mode(Mode::Chats, cx);
            this.set_mode(changes_mode(), cx);
            this.dock_to(DockSide::Right, cx);
        });
        let now = sidebar.read_with(cx, |this, _| this.preferences());
        assert_eq!(
            (now.visibility, now.mode),
            (Visibility::Open, changes_mode())
        );
        assert_eq!(events.get(), 0, "nothing for the shell to save");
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
