use browser::PageUpdate;
use gpui::{ClipboardItem, Context};
use layout::Tab;
use protocol::PaneId;

use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::drive::hosts::browser::pick_effect::PickEffect;
use crate::shell::window::notice::notice_key::NoticeKey;

impl ShellView {
    pub(crate) fn pick_in_focused(
        &mut self,
        seat: Seat,
        cx: &mut Context<'_, Self>,
    ) {
        let focused = self.state.showing_in(seat).and_then(Tab::focused);
        let Some(pane) = focused.filter(|pane| self.source.bars().is_browser(pane)) else {
            return;
        };
        let pane = pane.clone();
        self.toggle_pick(&pane, cx);
    }

    pub(super) fn toggle_pick(
        &mut self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        let action = self.source.bars().toggle_pick(pane, cx);
        if let Err(error) = self.state.host().browse(pane, &action) {
            tracing::warn!(%error, "the browser pane could not start a pick");
            self.source.bars().finish_pick(pane, cx);
        }
    }

    pub(crate) fn finish_picks(
        &mut self,
        picks: Vec<(PaneId, PageUpdate)>,
        cx: &mut Context<'_, Self>,
    ) {
        for (pane, update) in picks {
            self.finish_pick(&pane, &update, cx);
        }
    }

    fn finish_pick(
        &mut self,
        pane: &PaneId,
        update: &PageUpdate,
        cx: &mut Context<'_, Self>,
    ) {
        let asked = self.source.bars().finish_pick(pane, cx).then_some(update);
        let Some(effect) = effect_of(asked, pane.as_str()) else {
            return;
        };
        self.carry_out(effect, cx);
    }

    fn carry_out(
        &mut self,
        effect: PickEffect,
        cx: &mut Context<'_, Self>,
    ) {
        let PickEffect { copy, notice } = effect;
        if let Some(text) = copy {
            cx.write_to_clipboard(ClipboardItem::new_string(text));
        }
        if let Some(notice) = notice {
            self.show_notice(NoticeKey::Command, notice, cx);
        }
    }
}

fn effect_of(
    asked: Option<&PageUpdate>,
    tab: &str,
) -> Option<PickEffect> {
    asked.map(|update| PickEffect::of(update, tab))
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use keymap::ShellCommand;

    use panehost::BrowseAction;

    use super::*;
    use crate::panes::surface::kinds::core::core_panes::BROWSER;
    use crate::shell::shell_view::test_support::{keys_of, open_shell, panes_of};

    fn show_page(
        shell: &mut ShellView,
        pane: &PaneId,
    ) {
        let page = browser::PageUrl::parse("https://example.test/").unwrap();
        shell.state.browse(pane, &BrowseAction::Go(page)).unwrap();
        let bounds = webview::Bounds {
            x: 0.0,
            y: 0.0,
            width: 400.0,
            height: 300.0,
        };
        let corners = webview::Corners::default();
        let shown = panehost::VisiblePane::whole(pane.clone(), bounds, corners);
        let main = panehost::PaneWindow::new(webview::ParentWindow::X11(9), vec![shown]);
        shell.state.sync((main, Vec::new()), &());
    }

    #[gpui::test]
    fn the_pick_shortcut_picks_in_the_focused_browser_tab(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let shell = opened.shell.clone();
        opened
            .window
            .simulate_keystrokes(&keys_of(ShellCommand::NewBrowser));
        opened.window.run_until_parked();
        let pane = shell.update(&mut opened.window, |shell, _| {
            let pane = panes_of(shell, BROWSER).remove(0);
            show_page(shell, &pane);
            pane
        });
        opened
            .window
            .simulate_keystrokes(&keys_of(ShellCommand::PickElement));
        shell.update(&mut opened.window, |shell, cx| {
            assert!(shell.source.bars().finish_pick(&pane, cx), "picking");
        });
    }

    #[test]
    fn a_result_nobody_asked_for_has_no_effect() {
        let update = PageUpdate::PickFailed {
            message: "x".into(),
        };
        assert_eq!(effect_of(None, "p1"), None);
        assert!(effect_of(Some(&update), "p1").is_some());
    }
}
