use codeview::Thread;
use gpui::{App, Context, Window};
use sheet::{Answer, Face};
use slotview::{Segment, Tone};
use stage::Page;
use stageview::{Filling, Foot, Header, Title, Words};

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::phone_view::work::page::beside::Top;

pub(crate) const TO_THE_FILES: &str = "open-files";
pub(crate) const TO_SAVE: &str = "save";
const SAVE: &str = "Save";
const DISK: &str = "FloppyDisk";
const FILES_SIDEBAR: &str = "Files sidebar";
const SIDEBAR: &str = "SidebarToggleRight";

impl PhoneView {
    pub(crate) fn bring_the_pages(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let desk = &self.work.desk;
        desk.update(cx, codeview::Workspace::keep_a_chat_ready);
        self.show_the_thread(cx);
    }

    pub(crate) fn show_the_code(
        &mut self,
        thread: Option<&Thread>,
        cx: &mut Context<'_, Self>,
    ) {
        let top = thread.map(|thread| {
            let words = self.words_of_the_code(thread, cx);
            (words, self.buttons_of_the_code(cx))
        });
        if self.work.beside.top == top {
            return;
        }
        self.work.beside.top.clone_from(&top);
        let filled = top.map(|top| self.fillings(top));
        let [code, files] = filled.unwrap_or_default();
        self.stage.update(cx, |stage, cx| {
            stage.fill(Page::Code, code, cx);
            stage.fill(Page::Files, files, cx);
        });
    }

    fn fillings(
        &self,
        top: Top,
    ) -> [Filling; 2] {
        let [code, files] = self.work.beside.bodies();
        let code = Filling {
            header: Some(header(top)),
            body: code,
            foot: Foot::AboveTheEdge,
        };
        let files = Filling {
            header: None,
            body: files,
            ..Filling::default()
        };
        [code, files]
    }

    pub(crate) fn name_the_shown_file(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let thread = self.work.desk.read(cx).thread().cloned();
        let shown = thread.filter(|_| self.work.beside.top.is_some());
        if let Some(thread) = shown {
            self.show_the_code(Some(&thread), cx);
        }
    }

    pub(crate) fn turn_the_files(
        &self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let page = match self.stage.read(cx).stage().opened() {
            Page::Files => Page::Code,
            _ => Page::Files,
        };
        self.turn_to(page, window, cx);
    }

    pub(crate) fn tell_the_code(
        &self,
        answer: &Answer,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.work
            .beside
            .code
            .update(cx, |code, cx| code.answer(answer, window, cx));
    }

    pub(crate) fn tab_to_close(
        &self,
        cx: &App,
    ) -> Option<protocol::PaneId> {
        let is_seen = matches!(self.route.page(), Page::Code | Page::Files);
        self.work.desk.read(cx).shown_pane().filter(|_| is_seen)
    }

    pub(crate) fn close_the_tab(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        self.work.desk.update(cx, codeview::Workspace::close_shown);
    }

    fn buttons_of_the_code(
        &self,
        cx: &App,
    ) -> Vec<Face> {
        let is_unsaved = self.work.desk.read(cx).is_shown_unsaved();
        let save = is_unsaved.then(|| Face::new((TO_SAVE, SAVE), DISK));
        let files = Face::new((TO_THE_FILES, FILES_SIDEBAR), SIDEBAR);
        save.into_iter().chain([files]).collect()
    }

    fn words_of_the_code(
        &self,
        thread: &Thread,
        cx: &App,
    ) -> Words {
        let file = self.work.desk.read(cx).shown_path();
        let parts = [Some(thread.route.clone()), file];
        let parts: Vec<_> = parts.into_iter().flatten().collect();
        let place = Segment {
            text: parts.join("/"),
            tone: Tone::Muted,
            mono: true,
        };
        Words {
            name: thread.title.clone().into(),
            place: vec![place],
            opens: None,
        }
    }
}

fn header((words, buttons): Top) -> Header {
    Header {
        title: Title::Words(words),
        buttons,
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Edges, Modifiers, TestAppContext, point, px};
    use protocol::HostId;
    use store::Outcome;

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, begin, open};
    use sidebar::DemoShell;

    fn in_a_thread(cx: &mut TestAppContext) -> Opened {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        open(cx, (route, px(402.0)))
    }

    #[gpui::test]
    fn the_code_says_which_file_is_shown_and_leads_to_the_files(cx: &mut TestAppContext) {
        let mut opened = in_a_thread(cx);
        opened.press("open-code-thread");
        opened.settle();
        assert_eq!(opened.standing().0, Page::Code);
        let place = |opened: &mut Opened| opened.read_part("title-code").value;
        let before = place(&mut opened).expect("where the thread works");
        opened.at_the_desk(|desk, cx| desk.open_file("src/main.rs", cx));
        opened.settle();
        let file = format!("{before}/src/main.rs");
        assert_eq!(place(&mut opened).as_deref(), Some(file.as_str()));
        opened.press("open-files-code");
        opened.settle();
        assert_eq!(opened.standing().0, Page::Files);
        assert_eq!(opened.part_label("files heading"), "Files");
        for back in [
            r#"{"kind":"pressHeaderButton","id":"open-files-code"}"#,
            r#"{"kind":"escape"}"#,
        ] {
            assert_eq!(opened.part_label("open-files-code"), "Files sidebar");
            opened.tell(back);
            opened.settle();
            assert_eq!(opened.standing().0, Page::Code);
            opened.press("open-files-code");
            opened.settle();
        }
    }

    #[gpui::test]
    fn the_new_tab_opens_what_it_offers_and_a_tab_closes(cx: &mut TestAppContext) {
        let mut opened = in_a_thread(cx);
        opened.press("open-code-thread");
        opened.settle();
        opened.press_part("open new-file");
        opened.settle();
        assert_eq!(opened.tabs(), 1);
        opened.press_part("close p2");
        opened.settle();
        assert_eq!(opened.tabs(), 0);
    }

    #[gpui::test]
    fn the_tabs_stand_right_above_the_keyboard_or_the_edge(cx: &mut TestAppContext) {
        let mut opened = in_a_thread(cx);
        opened.sides.set(Edges {
            bottom: px(34.0),
            ..Edges::default()
        });
        opened.press("open-code-thread");
        opened.settle();
        for (height, room) in [(0, 34.0), (308, 308.0), (360, 360.0), (20, 34.0), (0, 34.0)] {
            opened.tell(&format!(
                r#"{{"kind":"keyboard","height":{height},"duration":0.25,"curve":7,"holder":"gpui"}}"#
            ));
            opened.settle();
            let free = px(874.0 - room) - opened.part("New tab").bottom();
            assert_eq!(free, px(10.0), "a keyboard of {height}");
        }
    }

    fn in_the_header(opened: &mut Opened) -> Vec<String> {
        opened.settle();
        let mut glass = opened.glass();
        glass.sort_by(|one, other| one.frame.x.total_cmp(&other.frame.x));
        glass.into_iter().map(|button| button.face.id).collect()
    }

    const CLEAN: [&str; 2] = ["back-code", "open-files-code"];
    const UNSAVED: [&str; 3] = ["back-code", "save-code", "open-files-code"];

    #[gpui::test]
    fn a_changed_file_in_front_has_a_button_that_saves_it(cx: &mut TestAppContext) {
        let mut opened = in_a_thread(cx);
        opened.press("open-code-thread");
        opened.settle();
        assert_eq!(in_the_header(&mut opened), CLEAN, "no file");
        opened.press_part("open new-file");
        assert_eq!(in_the_header(&mut opened), CLEAN, "an unchanged file");
        opened
            .window
            .simulate_click(point(px(200.0), px(400.0)), Modifiers::none());
        opened.window.simulate_input("x");
        assert_eq!(in_the_header(&mut opened), UNSAVED, "typed");
        opened.at_the_desk(|desk, cx| desk.open_file("b.rs", cx));
        assert_eq!(in_the_header(&mut opened), CLEAN, "another in front");
        opened.press_part("tab p2");
        assert_eq!(in_the_header(&mut opened), UNSAVED, "in front again");
        opened.press("save-code");
        let asked = opened.alert().expect("it asks for a name");
        assert!(asked.field.is_some(), "{asked:?}");
    }

    fn open_three(opened: &mut Opened) {
        for file in ["a.rs", "b.rs", "c.rs"] {
            opened.at_the_desk(|desk, cx| desk.open_file(file, cx));
        }
        opened.settle();
    }

    #[gpui::test]
    fn as_many_tabs_stay_open_as_the_person_chose(cx: &mut TestAppContext) {
        let mut opened = in_a_thread(cx);
        for (limit, stay) in [(2.0, 2), (9.0, 3)] {
            opened.set("maxOpenTabs", limit);
            open_three(&mut opened);
            assert_eq!(opened.tabs(), stay);
        }
    }

    #[gpui::test]
    fn a_tab_goes_with_its_extension(cx: &mut TestAppContext) {
        let mut opened = in_a_thread(cx);
        opened.send(Outcome::OpenIdeTab {
            extension: "git".to_owned(),
            tab: "review".to_owned(),
            params: Vec::new(),
        });
        opened.at_the_desk(|desk, cx| desk.open_file("src/main.rs", cx));
        opened.settle();
        assert_eq!(opened.tabs(), 2);
        let local = HostId::new("local").unwrap();
        opened.web.declare_no_tabs_on(&local);
        opened.change();
        assert_eq!(opened.tabs(), 1);
    }

    #[gpui::test]
    fn the_tabs_of_another_computer_stay_when_the_shown_one_has_no_such_tab(
        cx: &mut TestAppContext
    ) {
        let mut opened = in_a_thread(cx);
        opened.send(Outcome::OpenIdeTab {
            extension: "git".to_owned(),
            tab: "review".to_owned(),
            params: Vec::new(),
        });
        let devbox = HostId::new("devbox").unwrap();
        opened.web.declare_no_tabs_on(&devbox);
        opened.show_host("devbox");
        opened.send(Outcome::ExtensionsChanged(devbox));
        assert_eq!(opened.tabs(), 1);
    }

    #[gpui::test]
    fn a_switch_before_the_first_rest_leaves_the_other_computer_its_tabs(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("devbox");
        route.open_thread(("site", "t9"));
        route.stand_at(Page::Threads, 0);
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        let mut opened = begin(cx, (route, px(402.0)), DemoShell::rich());
        opened.send(Outcome::OpenIdeTab {
            extension: "git".to_owned(),
            tab: "review".to_owned(),
            params: Vec::new(),
        });
        assert_eq!(opened.tabs(), 1);
        opened
            .web
            .declare_no_tabs_on(&HostId::new("devbox").unwrap());
        opened.show_host("devbox");
        assert_eq!(opened.rested(), 0, "nothing came to rest yet");
        assert_eq!(opened.tabs(), 1);
    }
}
