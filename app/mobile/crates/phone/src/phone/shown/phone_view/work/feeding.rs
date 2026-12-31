use codeview::Choices;
use gpui::{App, Context};
use pagefeed::setting_values;
use panehost::PaneHost;
use protocol::{
    DisplayText, ExtensionStatus, HostId, PaneId, ShellFrame, ShellPart, StatusKind, Surroundings,
};
use settings::Key;
use store::extensions::ThreadSlots;

use crate::phone::shown::phone_view::PhoneView;

const DRAWN_HERE: [ShellPart; 7] = [
    ShellPart::Header,
    ShellPart::Models,
    ShellPart::Add,
    ShellPart::Menu,
    ShellPart::Places,
    ShellPart::Name,
    ShellPart::Confirm,
];

impl PhoneView {
    pub(crate) fn feed_the_pages(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        let (hosts, agents) = (self.ports.pages.hosts(), self.ports.pages.agents());
        let stored = &self.ports.settings.settings;
        let settings = setting_values(|key| stored.get(key));
        let choices = Choices::read(|key| stored.get(&Key::new(key)));
        let keys = self.ports.hosts.keymap().forwarded(&[]);
        if let Some(host) = self.named_host() {
            let desk = &self.work.desk;
            desk.update(cx, |desk, _| desk.take_extensions_from(host));
        }
        self.work.desk.update(cx, |desk, cx| {
            desk.tell_pages(|pages| pages.set_shell_parts(DRAWN_HERE.into()));
            desk.tell_pages(|pages| pages.set_paired_hosts(hosts));
            desk.tell_pages(|pages| pages.set_settings(settings?));
            desk.tell_pages(|pages| pages.set_agents_revision(agents));
            desk.tell_pages(|pages| pages.set_keybindings(keys));
            desk.follow_choices(choices, cx);
            desk.data_changed(cx);
        });
        self.close_departed(cx);
        self.send_slots(cx);
    }

    fn close_departed(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        let gone = self.ports.pages.departed();
        if gone.is_empty() {
            return;
        }
        self.work
            .desk
            .update(cx, |desk, cx| desk.close_threads(&gone, cx));
    }

    pub(crate) fn surround_the_pages(
        &self,
        surroundings: Surroundings,
        cx: &mut App,
    ) {
        self.work.desk.update(cx, |desk, _| {
            desk.tell_pages(|pages| pages.set_surroundings(surroundings));
        });
    }

    pub(crate) fn follow_extensions(
        &self,
        host: &HostId,
        cx: &mut Context<'_, Self>,
    ) {
        if self.named_host().as_ref() == Some(host) {
            self.show_statuses(&self.ports.pages.statuses(host), cx);
        }
    }

    fn named_host(&self) -> Option<HostId> {
        let shown = self.ports.places.shown_host()?;
        HostId::new(shown.as_str()).ok()
    }

    pub(super) fn feed_a_new_page(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        self.send_slots(cx);
        let statuses = self
            .named_host()
            .map_or_default(|host| self.ports.pages.statuses(&host));
        let halted = |status: &ExtensionStatus| status.status() != StatusKind::Running;
        let halted: Vec<_> = statuses.into_iter().filter(halted).collect();
        self.show_statuses(&halted, cx);
    }

    pub(crate) fn attach_to_the_page(
        &self,
        (pane, kind, blob): (&str, &str, &str),
        cx: &mut App,
    ) {
        let named = DisplayText::new(kind).and_then(|kind| Ok((kind, DisplayText::new(blob)?)));
        let frame =
            named.map(|(type_id, blob_key)| ShellFrame::ComposerAttach { type_id, blob_key });
        self.work.desk.update(cx, |desk, _| {
            desk.tell_pages(|pages| pages.send(&PaneId::new(pane)?, &frame?));
        });
    }

    fn show_statuses(
        &self,
        statuses: &[ExtensionStatus],
        cx: &mut Context<'_, Self>,
    ) {
        for status in statuses {
            self.work
                .desk
                .update(cx, |desk, cx| desk.show_status(status, cx));
        }
    }

    fn send_slots(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        let desk = self.work.desk.read(cx);
        let mounted = desk.chat().filter(|_| !self.work.is_loading(cx));
        let Some((chat, slots)) = mounted.zip(self.slots()) else {
            return;
        };
        let frames = frames(slots);
        self.work.desk.update(cx, |desk, _| {
            desk.tell_pages(|pages| send_all(pages, &chat, frames.as_ref()));
        });
    }
}

pub(super) fn send_all(
    pages: &PaneHost,
    chat: &PaneId,
    frames: &[ShellFrame],
) -> panehost::Result<()> {
    frames.iter().try_for_each(|frame| pages.send(chat, frame))
}

fn frames(slots: ThreadSlots) -> impl AsRef<[ShellFrame]> {
    [
        ShellFrame::ThreadHeaderChips { items: slots.chips },
        ShellFrame::ThreadNotices {
            items: slots.notices,
        },
        ShellFrame::ComposerActions {
            items: slots.composer_actions,
        },
        ShellFrame::AttachmentTypes {
            items: slots.attachment_types,
        },
        ShellFrame::BlockRenderers {
            items: slots.block_renderers,
        },
    ]
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::open;

    #[gpui::test]
    fn a_page_knows_what_ios_draws_and_where_it_stands(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        let mut opened = open(cx, (route, px(402.0)));
        opened.set("browserSearchEngine", "duck");
        for part in [
            "header", "models", "add", "menu", "places", "name", "confirm",
        ] {
            assert!(opened.web.heard(part), "{part}");
        }
        assert!(opened.web.heard("browserSearchEngine"));
        opened.tell(
            r#"{"kind":"surroundings","safeArea":{"top":59,"left":0,"bottom":34,"right":0},"dark":false,"textScale":1,"traits":["boldText"]}"#,
        );
        assert!(opened.web.heard("boldText"));
        opened.web.agents.set(41);
        opened.change();
        assert!(opened.web.heard("agents.changed"));
    }

    #[gpui::test]
    fn an_attachment_of_an_extension_reaches_the_page_that_asked(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        let mut opened = open(cx, (route, px(402.0)));
        let view = opened.ear.view.clone();
        let pane = view.read_with(&opened.window, |view, cx| view.work.desk.read(cx).chat());
        let pane = pane.expect("a thread is shown").to_string();
        opened.send(store::Outcome::Attach {
            pane,
            type_id: "drawing".to_owned(),
            blob_key: "b1".to_owned(),
        });
        assert!(opened.web.heard("b1"));
    }
}
