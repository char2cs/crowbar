use gpui::{Bounds, Context, Pixels, WindowId};
use panehost::{LayoutSnapshot, PaneWindow, SidebarPanel, VisiblePane, chat_type};
use protocol::PaneId;
use sidebar::PanelEntry;
use stage::Page;
use webview::{Corners, Placement};

use crate::look::page_look::look_of;
use crate::workspace::Workspace;
use crate::workspace::pane::page::kinds::Kinds;
use crate::workspace::pane::page::pages::Place;
use crate::workspace::part::section::Section;
use crate::workspace::part::trouble::Trouble as _;

const OPAQUE: f32 = 1.0;

impl Workspace {
    pub fn place(
        &mut self,
        page: Page,
        place: Option<Place>,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(held) = self.pages.place_on(page) else {
            return;
        };
        if *held != place {
            *held = place;
            self.sync(cx);
            self.tell_the_chat_its_height(0.0);
        }
    }

    pub fn round_the_chat(
        &mut self,
        corners: gpui::Corners<Pixels>,
    ) {
        self.pages.chat_corners = Corners {
            top_left: corners.top_left.into(),
            top_right: corners.top_right.into(),
            bottom_right: corners.bottom_right.into(),
            bottom_left: corners.bottom_left.into(),
        };
    }

    pub(crate) fn dress(
        &mut self,
        window: WindowId,
        cx: &mut Context<'_, Self>,
    ) {
        let look = look_of(window, cx);
        if self.pages.look != look {
            self.pages.look = look;
            self.sync(cx);
        }
    }

    pub fn keep_a_chat_ready(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(chat) = chat_type().or_tell("keeping a chat ready") {
            self.pages.host.keep_ready(chat);
            self.sync(cx);
        }
    }

    pub(crate) fn sync(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.claim_shown_terminal(cx);
        let pages = [self.chat_place(), self.tab_place(), self.panel_place()];
        let visible = pages.into_iter().chain([self.dialog_place()]);
        let visible = visible.flatten().collect();
        let window = PaneWindow::new(self.pages.parent, visible);
        let kinds = Kinds(&self.editors);
        let snapshot = LayoutSnapshot::from_layout(
            self.layout.layout(),
            window.with_look(self.pages.look.clone()),
        )
        .with_keyboard(self.pages.keys.clone())
        .with_kinds(&kinds);
        let report = self.pages.host.sync(&snapshot);
        if let Some(error) = report.failure {
            tracing::warn!(%error, "a page did not follow the tabs");
        }
        self.cover_again();
        self.pages_did(report.events, cx);
    }

    pub(crate) fn shown_section(&self) -> Section {
        let panel = self.shown_panel();
        panel.map_or_default(|entry| Section::Panel(entry.panel))
    }

    pub(crate) fn shown_panel(&self) -> Option<PanelEntry> {
        let Section::Panel(shown) = &self.section else {
            return None;
        };
        let panels = self.folder.extension_panels();
        panels.into_iter().find(|entry| &entry.panel == shown)
    }

    fn chat_place(&self) -> Option<VisiblePane> {
        let nowhere = (Bounds::default(), Bounds::default());
        let place = self.pages.chat.unwrap_or(nowhere);
        Some(VisiblePane {
            corners: self.pages.chat_corners,
            ..placed(self.chat()?, place)
        })
    }

    fn tab_place(&self) -> Option<VisiblePane> {
        let pane = self.shown_pane()?;
        let is_page = !self.editors.draws(&pane) && !self.terminals.is_terminal(&pane);
        let place = self.pages.code.filter(|_| is_page)?;
        Some(placed(pane, place))
    }

    fn panel_place(&self) -> Option<VisiblePane> {
        let (page, clip) = self.pages.panel?;
        let entry = self.shown_panel()?;
        let context = self.folder.panel_context();
        let panel = SidebarPanel {
            extension: entry.panel.extension,
            panel: entry.panel.panel,
            entry: entry.entry,
            thread_id: context.thread_id,
            folder_id: context.folder_id,
            window: None,
        };
        let placed = VisiblePane::sidebar(panel, within(clip), Corners::default());
        let placed = placed.or_tell("placing a panel")?;
        Some(VisiblePane {
            page: within(page),
            ..placed
        })
    }
}

fn placed(
    pane: PaneId,
    (page, clip): Place,
) -> VisiblePane {
    VisiblePane {
        page: within(page),
        ..VisiblePane::whole(pane, within(clip), Corners::default())
    }
}

pub(super) fn within(bounds: Bounds<Pixels>) -> webview::Bounds {
    webview::Bounds {
        x: bounds.origin.x.into(),
        y: bounds.origin.y.into(),
        width: bounds.size.width.into(),
        height: bounds.size.height.into(),
    }
}

pub(super) fn placement((page, seen): Place) -> Placement {
    Placement {
        page: within(page),
        clip: within(seen),
        opacity: OPAQUE,
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn one_page_of_the_tabs_is_seen_and_the_other_keeps_what_it_showed(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("one.md");
        let first = screen.shown_page();
        screen.open_file("two.md");
        let second = screen.shown_page();
        assert_eq!(screen.seen_pages(), std::slice::from_ref(&second));
        screen.press("tab one.md");
        assert_eq!(screen.seen_pages(), [first]);
        screen.open_file("three.md");
        assert!(screen.live_pages() <= 4, "no more than the phone keeps");
    }

    #[gpui::test]
    fn a_page_that_is_turned_away_is_not_seen(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("one.md");
        assert_eq!(screen.seen_pages().len(), 1);
        screen.turn_away(stage::Page::Code);
        assert_eq!(screen.seen_pages(), [] as [protocol::PaneId; 0]);
    }
}
