use gpui::{Context, Window};
use panehost::PageNotice;

use crate::panes::frozen::page_painted::PagePainted;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn on_page_notice(
        &mut self,
        notice: PageNotice,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.state.hear_page(notice);
        self.show_frozen(cx);
    }

    pub(crate) fn on_page_painted(
        &mut self,
        painted: &PagePainted,
        cx: &mut Context<'_, Self>,
    ) {
        self.state.page_painted(&painted.pane, painted.ticket);
        self.show_frozen(cx);
    }

    pub(crate) fn show_frozen(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        let pages = self.state.frozen_pages();
        let main = self.pane_area.placement.map(|(parent, _)| parent);
        let own = pages.iter().filter(|page| Some(page.window) == main);
        let own: Vec<panehost::FrozenPage> = own.cloned().collect();
        self.pane_area
            .frozen
            .update(cx, |layer, cx| layer.show(own, cx));
        self.show_floating_frozen(&pages, cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::shell::shell_view::tests::{Opened, open_started_shell, pictured};

    fn covers(call: &webview::Call) -> bool {
        let covered = Some(webview::Visibility::Covered);
        let set = match call {
            webview::Call::SetVisibility { visibility, .. } => Some(*visibility),
            _ => None,
        };
        set == covered
    }

    fn covered(mock: &webview::MockPlatform) -> usize {
        mock.calls().iter().filter(|call| covers(call)).count()
    }

    fn last_visibility(mock: &webview::MockPlatform) -> Option<webview::Visibility> {
        mock.calls().into_iter().rev().find_map(|call| match call {
            webview::Call::SetVisibility { visibility, .. } => Some(visibility),
            _ => None,
        })
    }

    fn frozen(opened: &mut Opened) -> Vec<bool> {
        let pages = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.state.frozen_pages());
        pages.iter().map(|page| page.settled).collect()
    }

    #[gpui::test]
    fn a_prompt_freezes_the_page_under_it_as_a_picture_and_thaws_it_when_it_closes(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_started_shell(cx);
        let before = covered(&opened.mock);
        let pane = opened.pane.clone();
        opened
            .shell
            .update_in(&mut opened.window, |shell, window, cx| {
                shell.ask_rename((&pane, "Chat"), window, cx);
            });
        opened.window.run_until_parked();
        assert!(
            opened.window.debug_bounds("ui-dialog").is_some(),
            "drawn in the window"
        );
        let shown = Some(webview::Visibility::Shown);
        assert_eq!(last_visibility(&opened.mock), shown, "live until pictured");
        pictured(&mut opened);
        assert_eq!(frozen(&mut opened), [true], "its picture is on screen");
        assert_eq!(
            covered(&opened.mock),
            before + 1,
            "the chat is covered under it"
        );
        opened.window.simulate_keystrokes("escape");
        opened.window.run_until_parked();
        assert_eq!(opened.window.debug_bounds("ui-dialog"), None, "closed");
        assert_eq!(last_visibility(&opened.mock), shown, "the chat shows again");
        assert_eq!(frozen(&mut opened), [true], "drawn until the page is back");
        let view = opened.mock.live_views()[0];
        opened.mock.finish_reveal(view).unwrap();
        opened.window.run_until_parked();
        assert!(
            frozen(&mut opened).is_empty(),
            "the picture went after the page"
        );
    }
}
