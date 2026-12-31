use gpui::{Context, Window};
use panehost::{SidebarPanel, VisiblePane};
use settings::{Client, PageId};
use sidebar::ProjectId;
use ui::Theme;
use webview::{Bounds, Corners};

use crate::phone::panel::settings::opening::Opening;
use crate::phone::panel::theme::theme_opening::ThemeOpening;
use crate::phone::shown::phone_view::PhoneView;
use crate::phone::swift::heard::key_command::KeyCommand;

const PANEL: &str = "settings";
const TITLE: &str = "Settings";

impl PhoneView {
    pub(crate) fn open_settings(
        &mut self,
        page: Option<PageId>,
    ) {
        let host = self.ports.places.shown_host();
        let space = self.ports.places.active_project();
        let shortcuts = KeyCommand::rebindable();
        self.panels.settings.open(Opening {
            host: host.map(|host| host.as_str().to_owned()),
            space: space.map(|space| self.space_name(&space)),
            client: Client::Touch { shortcuts },
            page,
        });
    }

    pub(crate) fn open_theme(
        &mut self,
        space: &ProjectId,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.ports.places.active_project().as_ref() != Some(space) {
            self.lead_the_desk_to(space.as_str());
            let path = (space.clone(), Vec::new());
            self.threads
                .update(cx, |threads, cx| threads.open_path(path, cx));
            self.follow(window, cx);
        }
        let backing = backdrop::conditions_of(&Theme::app(cx)).backing();
        self.panels.theme.open(ThemeOpening {
            space: space.as_str().to_owned(),
            title: self.space_name(space),
            backing,
        });
    }

    fn space_name(
        &self,
        space: &ProjectId,
    ) -> String {
        let mut spaces = self.ports.places.projects().into_iter();
        let listed = spaces.find(|listed| &listed.id == space);
        listed.map_or_default(|listed| listed.name)
    }

    pub(crate) fn open_the_shown_theme(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(space) = self.ports.places.active_project() {
            self.open_theme(&space, window, cx);
        }
    }

    pub(super) fn open_extension_page(
        &mut self,
        asked: (&str, &str, &str),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let (extension, name, entry) = asked;
        let panel = SidebarPanel {
            extension: extension.to_owned(),
            panel: PANEL.to_owned(),
            entry: entry.to_owned(),
            thread_id: None,
            folder_id: None,
            window: None,
        };
        let page = VisiblePane::sidebar(panel, Bounds::default(), Corners::default());
        match page {
            Ok(page) => self.show_dialog(((name, TITLE), page), window, cx),
            Err(error) => self.ports.fail(&error.to_string()),
        }
    }

    pub(crate) fn close_the_settings_of_what_is_off(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let gone = self.dialog.as_ref().and_then(|dialog| {
            let shown = (dialog.settings_on.as_ref()?, dialog.extension.as_deref()?);
            self.ports
                .extensions
                .dialog_gone((shown.0.as_str(), shown.1))
        });
        if let Some(reason) = gone {
            self.take_down_the_dialog(cx);
            self.show_note(reason, cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Context, TestAppContext, Window};
    use sidebar::{Command, ProjectId};

    use crate::phone::shown::phone_view::PhoneView;
    use crate::phone::shown::phone_view::panels::test_support::{
        SETTINGS_KEY, at_home, pages, theme_row, theme_title,
    };

    #[gpui::test]
    fn the_strip_and_a_key_open_the_settings(cx: &mut TestAppContext) {
        let mut opened = at_home(cx);
        assert_eq!(pages(&opened), [""; 0]);
        opened.tell(SETTINGS_KEY);
        assert_eq!(pages(&opened).len(), 1);
        let mut opened = at_home(cx);
        opened.open_the_hosts();
        opened.press_part("rail-settings");
        assert_eq!(pages(&opened).len(), 1);
    }

    #[gpui::test]
    fn the_theme_that_opens_is_the_shown_space_s(cx: &mut TestAppContext) {
        let mut opened = at_home(cx);
        opened.open_the_hosts();
        opened.press_part("rail-theme");
        assert_eq!(theme_title(&opened).as_deref(), Some("inv"));
    }

    #[gpui::test]
    fn a_space_goes_by_its_name_and_never_by_its_id(cx: &mut TestAppContext) {
        let mut opened = at_home(cx);
        opened.desk.name.set(Some("Studio"));
        opened.tell(SETTINGS_KEY);
        assert_eq!(theme_row(&opened).as_deref(), Some("Studio"));
        opened.tell(r#"{"kind":"press","id":"root:theme/open"}"#);
        assert_eq!(theme_title(&opened).as_deref(), Some("Studio"));
    }

    #[gpui::test]
    fn a_held_space_is_shown_before_its_theme_opens(cx: &mut TestAppContext) {
        let mut opened = at_home(cx);
        opened.pick("space website", "Edit Theme…");
        assert!(opened.asked(&Command::SelectProject(ProjectId::from("website"))));
        assert_eq!(theme_title(&opened).as_deref(), Some("website"));
    }

    #[gpui::test]
    fn an_extension_s_own_settings_open_as_a_page(cx: &mut TestAppContext) {
        let mut opened = at_home(cx);
        let view = opened.ear.view.clone();
        let own = ("notes", "Notes", "settings.html");
        let open = |view: &mut PhoneView, window: &mut Window, cx: &mut Context<'_, PhoneView>| {
            view.open_extension_page(own, window, cx);
        };
        view.update_in(&mut opened.window, open);
        opened.settle();
        assert_eq!(opened.part_label("dialog-title"), "Notes");
        assert!(opened.web.address().contains("settings"));
        opened.press_part("dialog-cancel");
        assert!(opened.find_part("dialog-title").is_none());
        view.update_in(&mut opened.window, open);
        opened.settle();
        let was_off = "Notes was turned off";
        opened.desk.gone.replace(Some(was_off.to_owned()));
        opened.change();
        assert!(opened.find_part("dialog-title").is_none());
        assert_eq!(opened.notes(), [was_off]);
    }
}
