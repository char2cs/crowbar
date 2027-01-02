use gpui::{App, Context};
use protocol::{PaneId, RequestId, Wish};
use sheet::{Answer, Request};

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::phone_view::work::wish::wished::Wished;
use crate::phone::swift::heard::wish_answer::{is_last, sheet_of, wish_answer};
use crate::phone::swift::said::wish::{changed_wish, is_sheet, wish};

type Asker<'a> = (&'a PaneId, RequestId);

impl PhoneView {
    pub(crate) fn grant(
        &mut self,
        (pane, id): Asker<'_>,
        wished: &Wish,
        cx: &Context<'_, Self>,
    ) {
        let wished = Wished {
            pane: pane.clone(),
            id,
            wish: wished.clone(),
            picked: Vec::new(),
            is_said: false,
        };
        self.work.wishes.insert(name((pane, id)), wished);
        self.say_the_wishes_in_sight(cx);
    }

    pub(crate) fn say_the_wishes_in_sight(
        &mut self,
        cx: &App,
    ) {
        let desk = self.work.desk.read(cx);
        let waiting = self
            .work
            .wishes
            .iter_mut()
            .filter(|(_, held)| !held.is_said);
        let due = waiting.filter(|(_, held)| !is_sheet(&held.wish) || desk.is_in_sight(&held.pane));
        let requests: Vec<_> = due
            .map(|(name, held)| {
                held.is_said = true;
                wish(name, &held.wish, |anchor| desk.frame_in(&held.pane, anchor))
            })
            .collect();
        requests
            .into_iter()
            .for_each(|request| self.say_or_tell(request));
    }

    pub(crate) fn change_wish(
        &mut self,
        asker: Asker<'_>,
        wished: &Wish,
    ) {
        let name = name(asker);
        let Some(held) = self.work.wishes.get_mut(&name) else {
            return;
        };
        held.wish = wished.clone();
        let is_said = held.is_said;
        if let Some(request) = changed_wish(&name, wished).filter(|_| is_said) {
            self.say_or_tell(request);
        }
    }

    pub(crate) fn drop_wish(
        &mut self,
        asker: Asker<'_>,
    ) {
        let id = name(asker);
        let Some(wished) = self.work.wishes.remove(&id) else {
            return;
        };
        self.close_the_wish(id, wished);
    }

    pub(crate) fn forget_wishes(
        &mut self,
        stays: impl Fn(&PaneId) -> bool,
    ) {
        let wishes = &mut self.work.wishes;
        let gone: Vec<_> = wishes
            .extract_if(.., |_, wished| !stays(&wished.pane))
            .collect();
        for (id, wished) in gone {
            self.close_the_wish(id, wished);
        }
    }

    fn close_the_wish(
        &self,
        id: String,
        wished: Wished,
    ) {
        if wished.is_said {
            self.ports.voice.say(&Request::Close { id });
        }
        self.let_go_of_files(wished);
    }

    pub(crate) fn wish_of(
        &self,
        answer: &Answer,
    ) -> Option<String> {
        let wishes = &self.work.wishes;
        if let Some(sheet) = sheet_of(answer) {
            return wishes.contains_key(sheet).then(|| sheet.to_owned());
        }
        let is_answered = |wished: &Wished| {
            wished.is_said && is_sheet(&wished.wish) && wish_answer(&wished.wish, answer).is_ok()
        };
        let mut open = wishes.iter().filter(|(_, wished)| is_answered(wished));
        open.next().map(|(name, _)| name.clone())
    }

    pub(crate) fn answer_wish(
        &mut self,
        name: &str,
        answer: &Answer,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(held) = self.work.wishes.get_mut(name) else {
            return;
        };
        if let Answer::AddFiles { files } = answer {
            held.picked
                .extend(files.iter().map(|file| file.path.clone()));
        }
        let wished = held.clone();
        if is_last(answer) {
            self.work.wishes.remove(name);
            self.let_go_of_files(wished.clone());
        }
        let told = match wish_answer(&wished.wish, answer) {
            Ok(told) => told,
            Err(error) => return tracing::warn!(%error, "an answer a page can't read"),
        };
        self.work.desk.update(cx, |desk, _| {
            desk.tell_pages(|pages| pages.answer_wish(&wished.pane, wished.id, told));
        });
    }

    fn let_go_of_files(
        &self,
        wished: Wished,
    ) {
        let paths = wished.picked;
        if !paths.is_empty() {
            self.ports.voice.say(&Request::DropFiles { paths });
        }
    }

    fn say_or_tell(
        &self,
        request: serde_json::Result<Request>,
    ) {
        match request {
            Ok(request) => self.ports.voice.say(&request),
            Err(error) => tracing::error!(%error, "a page's wish can't be shown"),
        }
    }
}

fn name((pane, id): Asker<'_>) -> String {
    format!("wish:{pane}:{}", id.get())
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sheet::{Request, Sheet};

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open};

    const PLACES: &str = r#"{"sdk":1,"kind":"sheet.show","id":7,"wish":{"kind":"places","title":"Where","places":[{"id":"here","title":"Here"}]}}"#;
    const CHANGED: &str = r#"{"sdk":1,"kind":"sheet.change","id":7,"wish":{"kind":"places","title":"Where","places":[],"chosen":"here"}}"#;
    const DROPPED: &str = r#"{"sdk":1,"kind":"sheet.close","id":7}"#;
    const MENU: &str = r#"{"sdk":1,"kind":"sheet.show","id":8,"wish":{"kind":"menu","anchor":{"x":10,"y":20,"width":30,"height":40},"groups":[{"entries":[{"id":"copy","title":"Copy","role":"plain","enabled":true}]}]}}"#;
    const FILES: &str = r#"{"sdk":1,"kind":"sheet.show","id":9,"wish":{"kind":"add","title":"Add","sources":[],"files":[],"attach":{"id":"a","title":"Attach","role":"main","enabled":true}}}"#;
    const CONFIRM: &str = r#"{"sdk":1,"kind":"sheet.show","id":10,"wish":{"kind":"confirm","title":"Stop?","accept":{"id":"yes","title":"Stop","role":"dangerous","enabled":true},"cancel":{"id":"no","title":"Keep","role":"cancel","enabled":true}}}"#;

    fn at_a_thread(cx: &mut TestAppContext) -> Opened {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        open(cx, (route, px(402.0)))
    }

    fn sheet(opened: &Opened) -> (String, String) {
        let shown = opened.spoken.last(|said| match said {
            Request::Show { id, sheet } => Some((id.clone(), format!("shown {}", kind(sheet)))),
            Request::Change { id, sheet } => Some((id.clone(), format!("changed {}", kind(sheet)))),
            Request::Close { id } => Some((id.clone(), "closed".to_owned())),
            _ => None,
        });
        shown.expect("a sheet")
    }

    fn kind(sheet: &Sheet) -> &'static str {
        match sheet {
            Sheet::Places(_) => "places",
            Sheet::Add(_) => "files",
            _ => "another",
        }
    }

    #[gpui::test]
    fn a_page_s_sheet_is_shown_changed_answered_and_closed(cx: &mut TestAppContext) {
        let mut opened = at_a_thread(cx);
        opened.page_says(PLACES);
        let (id, shown) = sheet(&opened);
        assert_eq!(shown, "shown places");
        opened.page_says(CHANGED);
        assert_eq!(sheet(&opened), (id.clone(), "changed places".to_owned()));
        opened.tell(r#"{"kind":"pickPlace","place":"here"}"#);
        assert!(opened.web.heard("pickPlace"));
        opened.page_says(DROPPED);
        assert_eq!(sheet(&opened), (id.clone(), "closed".to_owned()));
        opened.tell(&format!(r#"{{"kind":"closed","id":"{id}"}}"#));
        assert!(
            !opened.web.heard(r#""kind":"closed""#),
            "it is gone already"
        );
    }

    #[gpui::test]
    fn a_menu_opens_below_our_header_and_its_answer_is_the_last_one(cx: &mut TestAppContext) {
        let mut opened = at_a_thread(cx);
        let top = opened.part("title-thread").bottom();
        opened.page_says(MENU);
        let menu = opened.spoken.last(|said| match said {
            Request::Menu { id, anchor, .. } => Some((id.clone(), *anchor)),
            _ => None,
        });
        let (id, anchor) = menu.expect("a menu");
        assert_eq!((anchor.x, anchor.y), (10.0, f32::from(top) + 20.0));
        opened.tell(&format!(
            r#"{{"kind":"pickEntry","menu":"{id}","entry":"copy"}}"#
        ));
        assert!(opened.web.heard("pickEntry"));
        opened.tell(&format!(r#"{{"kind":"menuClosed","menu":"{id}"}}"#));
        assert!(!opened.web.heard(r#""kind":"closed""#));
    }

    #[gpui::test]
    fn files_picked_on_the_phone_and_a_confirmation_reach_the_page(cx: &mut TestAppContext) {
        let mut opened = at_a_thread(cx);
        opened.page_says(FILES);
        assert_eq!(sheet(&opened).1, "shown files");
        opened.tell(
            r#"{"kind":"addFiles","files":[{"name":"a.txt","path":"/tmp/a.txt","mime":"text/plain","bytes":3}]}"#,
        );
        assert!(opened.web.heard("/tmp/a.txt"));
        opened.page_says(CONFIRM);
        opened.press_alert("Stop", None);
        assert!(opened.web.heard("confirmed"));
    }

    #[gpui::test]
    fn picked_files_are_let_go_with_the_sheet_that_asked_for_them(cx: &mut TestAppContext) {
        const PICKED: &str =
            r#"{"kind":"addFiles","files":[{"name":"a","path":"/tmp/1/a","mime":"","bytes":3}]}"#;
        const CLOSED: &str = r#"{"sdk":1,"kind":"sheet.close","id":9}"#;
        type End = fn(&mut Opened, String);
        let ends: [End; 3] = [
            |opened, _| opened.page_says(CLOSED),
            |opened, id| opened.tell(&format!(r#"{{"kind":"closed","id":"{id}"}}"#)),
            |opened, _| {
                opened.web.end();
                opened.load();
            },
        ];
        let let_go = |opened: &Opened| {
            opened.spoken.all(|said| match said {
                Request::DropFiles { paths } => Some(paths.clone()),
                _ => None,
            })
        };
        let mut opened = at_a_thread(cx);
        for (ended, end) in ends.into_iter().enumerate() {
            opened.page_says(FILES);
            let (id, _) = sheet(&opened);
            opened.tell(PICKED);
            assert_eq!(let_go(&opened).len(), ended, "the page still reads it");
            end(&mut opened, id);
            assert_eq!(let_go(&opened), vec![["/tmp/1/a"]; ended + 1]);
        }
    }

    #[gpui::test]
    fn a_page_that_starts_again_has_no_sheet_open(cx: &mut TestAppContext) {
        let mut opened = at_a_thread(cx);
        opened.page_says(PLACES);
        opened.web.end();
        opened.load();
        assert_eq!(sheet(&opened).1, "closed");
    }

    #[gpui::test]
    fn a_sheet_waits_until_its_page_is_on_screen(cx: &mut TestAppContext) {
        let mut opened = at_a_thread(cx);
        let page = opened.web.shown().expect("the thread's page");
        opened.page_says(r#"{"sdk":1,"kind":"command.run","command":"newThread.dismiss"}"#);
        opened.settle();
        opened.web.post(page, PLACES);
        opened.settle();
        let shows = |opened: &Opened| {
            opened.spoken.all(|said| match said {
                Request::Show { id, .. } => Some(id.clone()),
                _ => None,
            })
        };
        assert_eq!(shows(&opened), Vec::<String>::new(), "nobody looks at it");
        opened.hear_outcome("chat");
        opened.settle();
        assert_eq!(shows(&opened).len(), 1);
    }
}
