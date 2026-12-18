use std::rc::Rc;

use layout::PaneInstance;

use crate::panes::strip::ide::tab::tab_looks;
use crate::panes::surface::content::source::shell_pane_source::{ChatNames, ShellPaneSource};

impl ShellPaneSource {
    pub(crate) fn naming(
        mut self,
        names: ChatNames,
    ) -> Self {
        self.names = names;
        self
    }

    pub(super) fn chat_name(
        &self,
        instance: &PaneInstance,
    ) -> Option<String> {
        tab_looks::chat_of(instance).and_then(|chat| (self.names)(chat))
    }
}

pub(crate) fn names_of(data: &Rc<store::Store>) -> ChatNames {
    let data = Rc::clone(data);
    Rc::new(move |chat| data.chat_row(chat).map(|row| row.label))
}

#[cfg(test)]
mod tests {
    use ideshell::TabLooks as _;
    use protocol::{PaneId, PaneTitle};

    use super::*;
    use crate::panes::strip::tracking::dirty::titles::Titles;
    use crate::panes::surface::browser::browser_bars::BrowserBars;
    use crate::panes::surface::content::source::ide_menu::ide_menu_panes::IdeMenuPanes;
    use crate::panes::surface::content::source::native_panes::NativePanes;
    use crate::panes::surface::kinds::core::serials::Serials;
    use crate::panes::surface::terminals::session::terminal_ids::TerminalIds;
    use crate::system::test_support::idle_terminals;

    fn chat(thread: &str) -> PaneInstance {
        PaneInstance {
            pane_id: PaneId::new(thread).unwrap(),
            type_id: protocol::PaneTypeId::new("core.chat").unwrap(),
            params: protocol::Params::default()
                .with("threadId", thread)
                .unwrap(),
            state: protocol::PaneState::default(),
        }
    }

    fn source(titles: Titles) -> ShellPaneSource {
        ShellPaneSource::new(
            titles,
            Serials::above(&layout::Layout::default()),
            BrowserBars::new(
                crate::panes::surface::browser::browser_ids::BrowserIds::default(),
                async_channel::unbounded().0,
            ),
            NativePanes::new(
                idle_terminals(TerminalIds::default()),
                IdeMenuPanes::new(async_channel::unbounded().0),
                crate::system::test_support::idle_editors(),
                crate::system::test_support::idle_settings(),
            ),
        )
        .naming(Rc::new(|chat| {
            (chat == "held").then(|| "Perf fixture".to_owned())
        }))
    }

    #[test]
    fn a_chat_tab_reads_its_chat_s_name_before_its_page_has_ever_loaded() {
        let titles = Titles::default();
        titles.set(
            PaneId::new("unheld").unwrap(),
            PaneTitle::new("From the page").unwrap(),
        );
        let source = source(titles);
        let cases = [
            ("a chat the store holds", "held", "Perf fixture"),
            ("a chat it does not hold", "unheld", "From the page"),
        ];
        for (name, thread, label) in cases {
            let look = source.tab_look(&chat(thread));
            assert_eq!(look.label.as_ref(), label, "{name}");
        }
    }
}
