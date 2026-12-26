pub(super) mod agents;
pub(super) mod devices;
pub(super) mod sessions;

use crate::schema::Page;
use crate::schema::PageGroup;

pub(super) fn pages() -> impl Iterator<Item = Page> {
    [agents::page(), devices::page(), sessions::page()]
        .into_iter()
        .map(|page| page.in_group(PageGroup::Engine))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn every_engine_page_is_in_the_engine_group() {
        let grouped = pages().all(|page| page.group() == PageGroup::Engine);
        assert!(grouped);
    }
}
