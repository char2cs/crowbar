mod appearance;
mod general;
pub(super) mod hosts;
pub(super) mod keybindings;
mod pane;

use crate::schema::Page;
use crate::schema::catalog::ExtensionSpec;

pub(super) fn pages(extensions: &[ExtensionSpec]) -> Vec<Page> {
    vec![
        general::page(),
        appearance::page(),
        pane::editor::page(),
        pane::terminal::page(),
        pane::files::page(),
        pane::browser::page(),
        keybindings::page(extensions),
        hosts::page(),
    ]
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::schema::PageGroup;

    #[test]
    fn every_client_page_is_in_the_client_group() {
        let grouped = pages(&[])
            .iter()
            .all(|page| page.group() == PageGroup::Client);
        assert!(grouped);
    }
}
