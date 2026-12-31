use std::collections::BTreeMap;

use gpui::{Context, Window};
use protocol::{Chip, PaneId};
use stage::Page;
use store::extensions::SlotAction;

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::phone_view::work::page::code_page::{TO_SAVE, TO_THE_FILES};
use crate::phone::shown::phone_view::work::page::thread_page::TO_THE_CODE;

impl PhoneView {
    pub(crate) fn bring_the_pages(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let desk = &self.work.desk;
        desk.update(cx, codeview::Workspace::keep_a_chat_ready);
        self.show_the_thread(cx);
    }

    pub(crate) fn press_the_title(
        &self,
        page: Page,
        cx: &mut Context<'_, Self>,
    ) {
        let slots = self.slots().filter(|_| page == Page::Thread);
        let chips = slots.into_iter().flat_map(|slots| slots.chips.0);
        let mut actions = chips.filter_map(|it| action_of(it.extension_id.as_str(), &it.item));
        let chat = self.work.desk.read(cx).chat();
        let Some((chat, action)) = chat.zip(actions.next()) else {
            return;
        };
        self.work
            .desk
            .update(cx, |desk, cx| desk.act(chat, action, cx));
    }

    pub(crate) fn press_in_the_header(
        &self,
        button: &str,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match button {
            TO_THE_CODE => self.turn_to(Page::Code, window, cx),
            TO_THE_FILES => self.turn_the_files(window, cx),
            TO_SAVE => self
                .work
                .desk
                .update(cx, |desk, cx| desk.save_shown(window, cx)),
            other => tracing::warn!(other, "nobody put this button there"),
        }
    }

    pub(super) fn act_for(
        &self,
        pane: &PaneId,
        action: &SlotAction,
    ) {
        let thread = self.route.thread_id().unwrap_or_default();
        if !self.ports.pages.act((pane.as_str(), thread), action) {
            tracing::warn!(%pane, ?action, "a slot action had no thread to run on");
        }
    }
}

fn action_of(
    extension: &str,
    chip: &Chip,
) -> Option<SlotAction> {
    let action = chip.action.as_ref()?;
    Some(SlotAction {
        extension: extension.to_owned(),
        action: action.as_str().to_owned(),
        params: BTreeMap::default(),
    })
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::open;

    const CHIPS: &str = r#"{"kind":"slot.thread-header.chips","items":[{"extensionId":"git","segments":[{"text":"behind","tone":"warning"}],"action":"git.pull"}]}"#;

    #[gpui::test]
    fn what_opens_no_tab_is_done_on_the_thread(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        let mut opened = open(cx, (route, px(402.0)));

        opened.web.give(CHIPS);
        opened.change();
        opened.press("title-thread");
        let acted = [("chat".to_owned(), "git.pull".to_owned())];
        assert_eq!(*opened.web.acted.borrow(), acted);
    }
}
