use layout::{Command, Layout, PaneInstance, Tab};
use protocol::{PaneId, PaneTypeId};

use crate::panes::strip::ide::closed::closed_item::ClosedItem;
use crate::panes::strip::ide::closed::closed_tab::ClosedTab;
use crate::panes::strip::tracking::focus::tab_context::context_of;
use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
use crate::panes::surface::terminals::session::terminal_ids::without_session;

const REMEMBERED: usize = 10;
const UNTITLED: &str = "untitled";

#[derive(Debug, Default)]
pub(crate) struct ClosedHistory {
    pub(crate) items: Vec<ClosedItem>,
}

impl ClosedHistory {
    pub(crate) fn restored(items: Vec<ClosedItem>) -> Self {
        let mut history = Self::default();
        history.remember(items);
        history
    }

    pub(crate) fn tabs(&self) -> impl Iterator<Item = &Tab> {
        self.items.iter().filter_map(ClosedItem::tab)
    }

    pub(crate) fn closing(
        layout: &Layout,
        command: &Command,
    ) -> Vec<ClosedItem> {
        let closed = layout.closed_by(command);
        let panes = closed
            .iter()
            .filter_map(|pane| layout.pane(pane))
            .filter_map(reopenable_tab)
            .map(ClosedItem::Pane);
        let emptied = layout.tabs().iter().rev();
        let emptied = emptied.filter(|tab| empties(&closed, tab)).cloned();
        let views = emptied.map(|tab| ClosedItem::View(ClosedTab { tab }));
        panes.chain(views).collect()
    }

    pub(crate) fn remember(
        &mut self,
        closed: Vec<ClosedItem>,
    ) {
        for item in closed {
            self.forget_superseded_by(&item);
            self.items.push(item);
        }
        self.keep_newest(|item| matches!(item, ClosedItem::Pane(_)));
        self.keep_newest(|item| matches!(item, ClosedItem::View(_)));
    }

    pub(crate) fn offers<T>(
        &self,
        wanted: impl Fn(&ClosedItem) -> Option<T>,
    ) -> bool {
        self.items.iter().any(|item| wanted(item).is_some())
    }

    pub(crate) fn take_newest<T>(
        &mut self,
        wanted: impl Fn(&ClosedItem) -> Option<T>,
    ) -> Option<T> {
        let mut newest_first = self.items.iter().enumerate().rev();
        let (at, found) =
            newest_first.find_map(|(at, item)| wanted(item).map(|found| (at, found)))?;
        self.items.remove(at);
        Some(found)
    }

    pub(crate) fn forget_panes_in(
        &mut self,
        reopened: &Tab,
    ) {
        let panes = reopened.pane_ids();
        let held: Vec<&PaneInstance> = panes.iter().filter_map(|id| reopened.pane(id)).collect();
        self.items.retain(|item| !item.shows_pane_in(&held));
    }

    pub(crate) fn forget_chatless_in(
        &mut self,
        spaces: &[String],
    ) {
        self.items.retain(|item| !item.is_chatless_in(spaces));
    }

    fn forget_superseded_by(
        &mut self,
        item: &ClosedItem,
    ) {
        let ClosedItem::View(newer) = item else {
            return;
        };
        self.items
            .retain(|older| !matches!(older, ClosedItem::View(older) if newer.supersedes(older)));
    }

    fn keep_newest(
        &mut self,
        kind: fn(&ClosedItem) -> bool,
    ) {
        let held = self.items.iter().filter(|item| kind(item)).count();
        let mut excess = held.saturating_sub(REMEMBERED);
        self.items.retain(|item| {
            let dropped = excess > 0 && kind(item);
            excess -= usize::from(dropped);
            !dropped
        });
    }
}

fn empties(
    closed: &[PaneId],
    tab: &Tab,
) -> bool {
    !tab.is_empty() && tab.pane_ids().iter().all(|pane| closed.contains(pane))
}

fn reopenable_tab(instance: &PaneInstance) -> Option<PaneSpec> {
    let view = instance.type_id.is_chat() || instance.type_id.as_str() == PaneTypeId::FOLDER;
    let ide = !view
        && context_of(&instance.params).is_some()
        && instance.state.as_value().get(UNTITLED).is_none();
    let mut spec = ide.then(|| PaneSpec::of(instance))?;
    if let Some(state) = without_session(instance) {
        spec.state = state;
    }
    Some(spec)
}

#[cfg(test)]
mod tests {
    use layout::TabId;
    use protocol::PaneId;

    use super::*;
    use crate::panes::surface::kinds::core::core_panes::{chat_params, chat_type};

    const PATH: &str = "path";

    fn open_pane(
        layout: &mut Layout,
        instance: PaneInstance,
    ) {
        let command = Command::OpenPane {
            tab: TabId(1),
            instance,
            placement: None,
        };
        layout.apply(command).unwrap();
    }

    fn file(id: &str) -> PaneInstance {
        let spec = PaneSpec::editor("c1", &format!("src/{id}.ts")).unwrap();
        spec.instance(PaneId::new(id).unwrap())
    }

    fn layout_of(instances: Vec<PaneInstance>) -> Layout {
        let mut layout = Layout::default();
        let add = Command::AddTab {
            id: TabId(1),
            title: String::new(),
            space: layout::SpaceId::default(),
        };
        layout.apply(add).unwrap();
        for instance in instances {
            open_pane(&mut layout, instance);
        }
        layout
    }

    fn chat(thread: &str) -> PaneInstance {
        PaneInstance {
            pane_id: PaneId::new("chat").unwrap(),
            type_id: chat_type().unwrap(),
            params: chat_params(thread).unwrap(),
            state: protocol::PaneState::default(),
        }
    }

    fn folder_view() -> PaneInstance {
        PaneInstance {
            pane_id: PaneId::new("board").unwrap(),
            type_id: PaneTypeId::new(PaneTypeId::FOLDER).unwrap(),
            params: protocol::Params::default().with("folderId", "f1").unwrap(),
            state: protocol::PaneState::default(),
        }
    }

    #[test]
    fn a_folder_view_is_no_ide_tab_to_reopen_by_itself() {
        let layout = layout_of(vec![folder_view()]);
        let closing = ClosedHistory::closing(&layout, &Command::CloseTab { tab: TabId(1) });
        assert_eq!(views(&closing), [1]);
        assert_eq!(closing.len(), 1, "only the window tab");
    }

    fn mixed() -> Layout {
        let untitled = PaneSpec::untitled("c1", ("1", "Untitled")).unwrap();
        let preview = PaneSpec::preview(
            "c1",
            (
                &protocol::DocumentPath::new("src/b.md").unwrap(),
                editor::Preview::Markdown,
            ),
        );
        layout_of(vec![
            chat("c1"),
            file("a"),
            untitled.instance(PaneId::new("u").unwrap()),
            preview.unwrap().instance(PaneId::new("p").unwrap()),
            file("b"),
        ])
    }

    fn path(spec: &PaneSpec) -> Option<String> {
        spec.state.as_value().get(PATH)?.as_str().map(str::to_owned)
    }

    fn paths(items: &[ClosedItem]) -> Vec<String> {
        items.iter().filter_map(file_path).collect()
    }

    fn file_path(item: &ClosedItem) -> Option<String> {
        let ClosedItem::Pane(spec) = item else {
            return None;
        };
        path(spec)
    }

    fn views(items: &[ClosedItem]) -> Vec<u64> {
        let views = items.iter().filter_map(|item| match item {
            ClosedItem::View(closed) => Some(closed.tab.id().0),
            ClosedItem::Pane(_) => None,
        });
        views.collect()
    }

    #[test]
    fn closing_a_tab_remembers_its_ide_tabs_and_then_the_tab_itself() {
        let closing = ClosedHistory::closing(&mixed(), &Command::CloseTab { tab: TabId(1) });
        assert_eq!(paths(&closing), ["src/a.ts", "src/b.md", "src/b.ts"]);
        assert_eq!(views(&closing), [1]);
        assert!(
            matches!(closing.last(), Some(ClosedItem::View(_))),
            "newest"
        );
    }

    #[test]
    fn closing_names_the_ide_tabs_the_command_closes_and_the_tabs_it_empties() {
        let layout = mixed();
        let one = |id: &str| PaneId::new(id).unwrap();
        let cases = [
            (
                Command::ClosePane { pane: one("a") },
                vec!["src/a.ts"],
                vec![],
            ),
            (
                Command::ClosePane { pane: one("chat") },
                vec!["src/a.ts", "src/b.md", "src/b.ts"],
                vec![1],
            ),
            (
                Command::ClosePanes {
                    panes: vec![one("u"), one("b")],
                },
                vec!["src/b.ts"],
                vec![],
            ),
            (Command::FocusPane { pane: one("a") }, vec![], vec![]),
        ];
        for (command, files, tabs) in cases {
            let closing = ClosedHistory::closing(&layout, &command);
            assert_eq!(paths(&closing), files, "{command:?}");
            assert_eq!(views(&closing), tabs, "{command:?}");
        }
    }

    fn closed_files() -> Vec<ClosedItem> {
        let layout = layout_of(vec![chat("c1"), file("a"), file("b")]);
        let both = ClosedHistory::closing(&layout, &Command::CloseTab { tab: TabId(1) });
        both.into_iter()
            .filter(|item| matches!(item, ClosedItem::Pane(_)))
            .collect()
    }

    #[test]
    fn an_entry_that_is_not_wanted_is_passed_over_and_stays_remembered() {
        let mut closed = ClosedHistory::default();
        closed.remember(closed_files());
        let older = |item: &ClosedItem| file_path(item).filter(|path| path == "src/a.ts");
        assert_eq!(closed.take_newest(older).as_deref(), Some("src/a.ts"));
        assert_eq!(paths(&closed.items), ["src/b.ts"]);
    }

    #[test]
    fn the_last_closed_comes_back_first_and_ten_of_each_kind_are_kept() {
        let mut closed = ClosedHistory::default();
        closed.remember(closed_files());
        assert_eq!(closed.take_newest(file_path).as_deref(), Some("src/b.ts"));
        assert!(closed.take_newest(file_path).is_some(), "then the other");
        assert!(closed.take_newest(file_path).is_none(), "then nothing");
        for thread in 0..=REMEMBERED {
            let layout = layout_of(vec![chat(&format!("c{thread}")), file("a")]);
            let close = Command::CloseTab { tab: TabId(1) };
            closed.remember(ClosedHistory::closing(&layout, &close));
        }
        assert_eq!(paths(&closed.items).len(), 10, "capped as develop");
        assert_eq!(views(&closed.items).len(), 10, "tabs apart from files");
    }
}
