use gpui::{
    AnyElement, Context, IntoElement as _, ParentElement as _, Styled as _, Window, div, px,
};
use ideshell::panel_icons;
use ui::{IconName, Pose, Surface, Theme};

use crate::files_page::FilesPage;
use crate::files_page::entry::Entry;
use crate::workspace::part::section::Section;

const FILES: &str = "Files";
const CORNERS: f32 = 22.0;
const MARGIN: f32 = 12.0;

impl FilesPage {
    pub(super) fn switch(
        &self,
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> Option<AnyElement> {
        let panels = self.workspace.read(cx).folder.extension_panels();
        if panels.is_empty() {
            return None;
        }
        let files = Entry {
            section: Section::Files,
            id: "section files".into(),
            title: FILES.into(),
            icons: (IconName::FolderOpen, IconName::FolderOpenFill),
        };
        let panels = panels.into_iter().map(|entry| Entry {
            id: format!("section {}.{}", entry.panel.extension, entry.panel.panel).into(),
            title: entry.title.into(),
            icons: panel_icons(&entry.icon),
            section: Section::Panel(entry.panel),
        });
        let entries = std::iter::once(files).chain(panels);
        let section = self.workspace.read(cx).shown_section();
        let entries: Vec<_> = entries
            .map(|entry| {
                let is_shown = section == entry.section;
                entry.draw(Pose::from(is_shown), window, cx)
            })
            .collect();
        let palette = Theme::of(window, cx).palette(Surface::Window);
        Some(
            div()
                .flex()
                .flex_none()
                .m(px(MARGIN))
                .rounded(px(CORNERS))
                .bg(palette.sidebar_element_idle())
                .children(entries)
                .into_any_element(),
        )
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sidebar::{ExtensionPanel, PanelEntry};

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_lone_section_needs_no_switch(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.turn_to_files();
        assert!(!screen.is_seen("section files"));
    }

    #[gpui::test]
    fn the_switch_turns_to_an_extension_s_panel_and_back(cx: &mut TestAppContext) {
        let mut screen = Screen::with_panel(cx);
        screen.turn_to_files();
        assert_eq!(screen.words_of("section git.changes"), "Changes");
        screen.press("section git.changes");
        assert_eq!(screen.words_of("files heading"), "Changes");
        assert_eq!(screen.seen_pages().len(), 1, "its page is shown");
        screen.press("section files");
        assert_eq!(screen.seen_pages(), [] as [protocol::PaneId; 0]);
        assert!(screen.is_seen("file README.md"));
    }

    #[gpui::test]
    fn a_panel_whose_extension_is_off_gives_way_to_the_files_until_it_is_back(
        cx: &mut TestAppContext
    ) {
        let mut screen = Screen::with_panel(cx);
        screen.turn_to_files();
        screen.press("section git.changes");
        let other = ExtensionPanel::new("notes", "all");
        let other = PanelEntry::new(other, "Notes", "note", "ui/index.html");
        let panels = screen.work.folder.panels.replace(vec![other]);
        screen.change();
        assert_eq!(screen.words_of("files heading"), "Files");
        assert_eq!(screen.selected().as_deref(), Some("Files"));
        assert!(screen.is_seen("file README.md"));
        assert_eq!(screen.seen_pages(), [] as [protocol::PaneId; 0]);
        screen.work.folder.panels.replace(panels);
        screen.change();
        assert_eq!(screen.words_of("files heading"), "Changes");
        assert_eq!(screen.seen_pages().len(), 1);
    }
}
