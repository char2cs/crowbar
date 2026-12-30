use crate::schema::Action;
use crate::schema::ButtonSpec;
use crate::schema::Heading;
use crate::schema::ListBlock;
use crate::schema::Need;
use crate::schema::Page;

pub(in crate::schema::catalog) const HOSTS: &str = "hosts";

pub(in crate::schema::catalog) const ADD: &str = "hosts.add";

pub(super) fn page() -> Page {
    Page::new("hosts", "Hosts", "hard-drives")
        .block(Heading::new(
            "Crowbar always runs on this computer. Add another machine running its own daemon to reach it from here too.",
        ).needing(Need::Daemon))
        .block(ListBlock::new(HOSTS, "No hosts.").states("Loading hosts...", "Crowbar could not load the hosts."))
        .block(ButtonSpec::new("Add host", Action::backend(ADD)).icon("plus"))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::schema::Block;

    #[test]
    fn heading_list_and_add_button_in_order() {
        let page = page();
        let kinds: Vec<&str> = page
            .blocks
            .iter()
            .map(|block| match block {
                Block::Heading(_) => "heading",
                Block::List(_) => "list",
                Block::Button(_) => "button",
                _ => "other",
            })
            .collect();
        assert_eq!(kinds, ["heading", "list", "button"]);
    }
}
