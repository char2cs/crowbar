use layout::{Command, Tab};
use protocol::PaneId;
use store::UNTITLED_CHAT;

use crate::panes::surface::kinds::core::core_panes::{THREAD_ID, THREAD_TITLE};
use crate::shell::shell_view::ShellView;

const KEPT_BYTES: usize = 60;
const RADIX: u8 = 16;

impl ShellView {
    pub(crate) fn remember_titles(&mut self) {
        let layout = self.state.layout();
        let panes = layout.tabs().iter().flat_map(Tab::pane_ids);
        let retitled = panes.filter_map(|pane| self.retitled(pane)).collect();
        self.state.apply(retitled);
    }

    fn retitled(
        &self,
        pane: PaneId,
    ) -> Option<Command> {
        let held = self.state.layout().pane(&pane)?;
        if !held.type_id.is_chat() {
            return None;
        }
        let title = self.data.chat_row(held.params.get(THREAD_ID)?)?.label;
        let kept = packed(&title);
        if title == UNTITLED_CHAT || held.params.get(THREAD_TITLE) == Some(kept.as_str()) {
            return None;
        }
        let params = held.params.clone().with(THREAD_TITLE, kept).ok()?;
        Some(Command::SetPaneParams { pane, params })
    }

    pub(crate) fn remembered_title(
        &self,
        pane: &PaneId,
    ) -> Option<String> {
        let held = self.state.layout().pane(pane)?;
        unpacked(held.params.get(THREAD_TITLE)?)
    }
}

fn packed(title: &str) -> String {
    let fitting = title
        .char_indices()
        .take_while(|(at, c)| at + c.len_utf8() <= KEPT_BYTES);
    let kept: String = fitting.map(|(_, c)| c).collect();
    let digits = kept.bytes().flat_map(|byte| [byte / RADIX, byte % RADIX]);
    let shown = digits.filter_map(|digit| char::from_digit(digit.into(), RADIX.into()));
    shown.collect()
}

fn unpacked(kept: &str) -> Option<String> {
    let digits = kept.chars().map(|c| c.to_digit(RADIX.into()));
    let digits: Vec<u32> = digits.collect::<Option<_>>()?;
    let bytes = digits.as_chunks::<2>().0.iter().map(|pair| byte_of(pair));
    String::from_utf8(bytes.collect::<Option<_>>()?).ok()
}

fn byte_of(pair: &[u32]) -> Option<u8> {
    let joined = pair
        .iter()
        .fold(0, |high, low| high * u32::from(RADIX) + low);
    u8::try_from(joined).ok()
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::shell::shell_view::test_support::open_shell;

    #[test]
    fn any_title_fits_a_pane_s_params_and_comes_back() {
        let (long, fitting) = ("é".repeat(100), "é".repeat(30));
        let cases = [
            ("Alpha plan", "Alpha plan"),
            (long.as_str(), fitting.as_str()),
        ];
        for (title, expected) in cases {
            let params = protocol::Params::default().with(THREAD_TITLE, packed(title));
            let kept = params
                .expect("a param")
                .get(THREAD_TITLE)
                .and_then(unpacked);
            assert_eq!(kept.as_deref(), Some(expected));
        }
    }

    #[gpui::test]
    fn a_pane_nobody_listed_has_no_remembered_title(cx: &mut gpui::TestAppContext) {
        let opened = open_shell(cx);
        let title = opened.shell.read_with(&opened.window, |shell, _| {
            shell.remembered_title(&opened.pane)
        });
        assert_eq!(title, None);
    }
}
