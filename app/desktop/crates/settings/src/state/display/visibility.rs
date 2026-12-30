use std::collections::BTreeSet;

use crate::schema::Block;
use crate::schema::Client;
use crate::schema::Condition;
use crate::schema::Page;
use crate::schema::PageId;
use crate::schema::Row;
use crate::schema::Schema;
use crate::schema::Scope;
use crate::schema::Section;
use crate::schema::catalog::AGENT_RECORDS;
use crate::state::display::visibility::query::Query;
use crate::state::display::visibility::slot::Slot;
use crate::values::Key;

mod conditions;
mod query;
mod slot;

#[derive(Debug, Clone, Default)]
pub(crate) struct Visibility {
    pages: Vec<PageId>,
    rows: BTreeSet<Key>,
    blocks: BTreeSet<(PageId, usize)>,
}

impl Visibility {
    pub(crate) fn compute(
        schema: &Schema,
        scope: &Scope<'_>,
        query: &str,
        agents: &[String],
    ) -> Self {
        let query = Query::new(query);
        let mut visibility = Self::default();
        let pages = schema.pages().iter();
        for page in pages
            .filter(|page| scope.client.meets(page.need))
            .filter(|page| {
                let names = agents_on(page, agents);
                query.is_blank()
                    || page
                        .index
                        .iter()
                        .any(|entry| query.finds_entry(entry, names))
            })
        {
            visibility.add_page(page, scope, &query);
        }
        visibility
    }

    fn add_page(
        &mut self,
        page: &Page,
        scope: &Scope<'_>,
        query: &Query,
    ) {
        self.pages.push(page.id.clone());
        let slots: Vec<Slot> = page
            .blocks
            .iter()
            .map(|block| self.slot(block, scope, query))
            .collect();
        let rows_missed = !query.is_blank() && !slots.contains(&Slot::Shown);
        let shown = (0..slots.len())
            .filter(|&index| slots.get(index) == Some(&Slot::Plain))
            .filter(|&index| rows_missed || owner_shown(&slots, index))
            .map(|index| (page.id.clone(), index));
        self.blocks.extend(shown);
    }

    fn slot(
        &mut self,
        block: &Block,
        scope: &Scope<'_>,
        query: &Query,
    ) -> Slot {
        match block {
            Block::Section(section) if self.add_rows(section, scope, query) => Slot::Shown,
            Block::Section(_) => Slot::Hidden,
            other if fits(other, scope.client) => Slot::Plain,
            _ => Slot::Absent,
        }
    }

    fn add_rows(
        &mut self,
        section: &Section,
        scope: &Scope<'_>,
        query: &Query,
    ) -> bool {
        let shown: Vec<&Row> = section
            .rows
            .iter()
            .filter(|row| scope.client.meets(row.need))
            .filter(|row| holds(row.when.as_ref(), scope))
            .filter(|row| query.finds_row(row))
            .collect();
        self.rows.extend(shown.iter().map(|row| row.key.clone()));
        !shown.is_empty()
    }

    pub(crate) fn pages(&self) -> &[PageId] {
        &self.pages
    }

    pub(crate) fn row(
        &self,
        row: &Row,
    ) -> bool {
        self.rows.contains(&row.key)
    }

    pub(crate) fn block(
        &self,
        page: &PageId,
        index: usize,
    ) -> bool {
        self.blocks.contains(&(page.clone(), index))
    }
}

fn agents_on<'a>(
    page: &Page,
    agents: &'a [String],
) -> &'a [String] {
    let lists_agents =
        |block: &Block| matches!(block, Block::List(list) if list.source() == AGENT_RECORDS);
    if page.blocks.iter().any(lists_agents) {
        return agents;
    }
    &[]
}

fn fits(
    block: &Block,
    client: &Client,
) -> bool {
    match block {
        Block::Heading(heading) => client.meets(heading.need),
        Block::Button(spec) => client.meets(spec.need),
        Block::Shortcuts(group) => group
            .shortcuts
            .iter()
            .any(|shortcut| client.carries_out(&shortcut.command)),
        _ => true,
    }
}

fn owner_shown(
    slots: &[Slot],
    index: usize,
) -> bool {
    let (before, after) = slots.split_at(index.min(slots.len()));
    let above = before.iter().rev().find_map(|slot| slot.section());
    let below = || after.iter().find_map(|slot| slot.section());
    above.or_else(below).is_none_or(|slot| slot == Slot::Shown)
}

fn holds(
    rule: Option<&Condition>,
    scope: &Scope<'_>,
) -> bool {
    rule.is_none_or(|rule| rule.holds(scope))
}

#[cfg(test)]
mod tests {
    use std::collections::BTreeSet;

    use super::*;
    use crate::keys::Shortcut;
    use crate::keys::ShortcutGroup;
    use crate::schema::Control;
    use crate::schema::Heading;
    use crate::schema::SearchEntry;
    use crate::values::Values;

    fn appearance() -> Page {
        Page::new("appearance", "Appearance", "paint-brush")
            .indexed([
                SearchEntry::new("Typography", "UI Font Size", "Adjust UI text")
                    .keywords(&["zoom"]),
            ])
            .block(
                Section::new("Typography")
                    .row(
                        Row::new("uiFontSize", "UI Font Size", Control::switch())
                            .describe("Adjust UI text"),
                    )
                    .row(Row::new(
                        "sidebarPosition",
                        "Sidebar Position",
                        Control::switch(),
                    )),
            )
    }

    fn agents() -> Page {
        Page::new("providers", "Agents", "robot")
            .indexed([
                SearchEntry::new(
                    "New chats",
                    "Open in chat view",
                    "Start on Chat rather than Terminal",
                ),
                SearchEntry::new("Agents", "Remove agent", "Delete a custom agent"),
            ])
            .block(Heading::new("The coding CLIs."))
            .block(Section::new("Agents").row(Row::new(
                "permission",
                "Permission level",
                Control::switch(),
            )))
            .block(Heading::new("Drag to reorder."))
            .block(
                Section::new("Chat").row(
                    Row::new("chatDefault", "Open in chat view", Control::switch())
                        .describe("Start on Chat rather than Terminal")
                        .when(Condition::capability("chat")),
                ),
            )
    }

    fn schema() -> Schema {
        let (appearance, agents) = (appearance(), agents());
        let keys = Page::new("keybindings", "Keybindings", "keyboard").block(
            ShortcutGroup::new("Tabs", "overrides")
                .shortcut(Shortcut::new("tabs.new", "New tab", "mod+t")),
        );
        Schema::new(vec![appearance, agents, keys]).unwrap()
    }

    fn compute(
        schema: &Schema,
        query: &str,
        capability: Option<&str>,
    ) -> Visibility {
        let values = Values::default();
        let capabilities: BTreeSet<String> = capability.into_iter().map(str::to_owned).collect();
        let scope = Scope {
            values: &values,
            defaults: schema.defaults(),
            capabilities: &capabilities,
            client: &Client::Desktop,
        };
        Visibility::compute(schema, &scope, query, &[])
    }

    fn page_ids(visibility: &Visibility) -> Vec<&str> {
        visibility.pages().iter().map(PageId::as_str).collect()
    }

    fn rows<'a>(
        schema: &'a Schema,
        visibility: &Visibility,
    ) -> Vec<&'a str> {
        schema
            .rows()
            .filter(|row| visibility.row(row))
            .map(|row| row.key.as_str())
            .collect()
    }

    #[test]
    fn without_a_query_every_applicable_page_row_and_block_shows() {
        let schema = schema();
        let visibility = compute(&schema, "  ", None);
        assert_eq!(
            page_ids(&visibility),
            ["appearance", "providers", "keybindings"]
        );
        assert_eq!(
            rows(&schema, &visibility),
            ["uiFontSize", "sidebarPosition", "permission"],
            "the conditional row is hidden"
        );
        assert!(visibility.block(&PageId::from("keybindings"), 0));
    }

    #[test]
    fn the_index_finds_pages_and_the_row_text_finds_rows() {
        type Case = (
            &'static str,
            &'static [&'static str],
            &'static [&'static str],
        );
        const CASES: &[Case] = &[
            ("zoom", &["appearance"], &[]),
            ("font size", &["appearance"], &["uiFontSize"]),
            ("adjust ui", &["appearance"], &["uiFontSize"]),
            ("typography", &["appearance"], &[]),
            ("terminal", &["providers"], &["chatDefault"]),
            ("new tab", &[], &[]),
            ("zzz", &[], &[]),
        ];
        let schema = schema();
        for &(query, pages, shown) in CASES {
            let visibility = compute(&schema, query, Some("chat"));
            assert_eq!(page_ids(&visibility), pages, "pages for {query:?}");
            assert_eq!(rows(&schema, &visibility), shown, "rows for {query:?}");
        }
    }

    #[test]
    fn a_plain_block_follows_the_section_it_sits_under() {
        let schema = schema();
        let agents = PageId::from("providers");
        let chat = compute(&schema, "terminal", Some("chat"));
        assert!(
            !chat.block(&agents, 0),
            "the heading goes with the hidden Agents section"
        );
        assert!(!chat.block(&agents, 2), "so does the list under it");
        let all = compute(&schema, "", None);
        assert!(all.block(&agents, 0) && all.block(&agents, 2));
    }

    #[test]
    fn what_no_row_answers_shows_the_blocks_the_index_found() {
        let schema = schema();
        let agents = PageId::from("providers");
        let removing = compute(&schema, "remove agent", Some("chat"));
        assert_eq!(page_ids(&removing), ["providers"]);
        assert!(removing.block(&agents, 0) && removing.block(&agents, 2));
    }
}
