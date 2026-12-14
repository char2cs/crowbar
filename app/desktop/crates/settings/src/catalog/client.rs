mod appearance;
mod browser;
mod editor;
mod files;
mod general;
pub(super) mod hosts;
pub(super) mod keybindings;
mod terminal;

use crate::catalog::ExtensionSpec;
use crate::schema::Page;

pub(super) fn pages(extensions: &[ExtensionSpec]) -> Vec<Page> {
    vec![
        general::page(),
        appearance::page(),
        editor::page(),
        terminal::page(),
        files::page(),
        browser::page(),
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
