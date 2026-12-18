use crate::error::{Error, Result};
use crate::identity::tab_id::TabId;
use crate::layout::Layout;
use crate::layout::tab::Tab;
use crate::layout::tab::pane_instance::PaneInstance;

impl Layout {
    pub(crate) fn check_standing(&self) -> Result<()> {
        let breaking = self.tabs.iter().flat_map(Tab::out_of_standing).next();
        breaking.map_or(Ok(()), |pane| Err(Error::NotTopLevel(pane)))
    }

    pub(crate) fn drop_out_of_standing(&mut self) -> Result<Vec<PaneInstance>> {
        let per_tab = self.tabs.iter_mut().map(Tab::drop_out_of_standing);
        let gone = per_tab.collect::<Result<Vec<_>>>()?;
        let emptied: Vec<TabId> = self
            .tabs
            .iter()
            .zip(&gone)
            .filter(|(tab, from_tab)| !from_tab.is_empty() && tab.is_empty())
            .map(|(tab, _)| tab.id())
            .collect();
        self.tabs.retain(|tab| !emptied.contains(&tab.id()));
        self.shown.retain(|_, shown| !emptied.contains(shown));
        Ok(gone.into_iter().flatten().collect())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::layout_fixtures::sample;
    use crate::test_support::tab_fixtures::id;

    #[test]
    fn a_layout_stands_until_one_of_its_tabs_holds_an_ide_pane_alone() {
        let mut layout = sample();
        assert_eq!(layout.check_standing(), Ok(()), "as built by commands");
        let alone = crate::test_support::tab_fixtures::editor("stray");
        let tab = &mut layout.tabs[1];
        let beside = crate::layout::tree::placement::Placement {
            target: id("c"),
            edge: crate::layout::tree::edge::Edge::Right,
        };
        tab.open(alone, Some(beside)).unwrap();
        assert_eq!(
            layout.check_standing(),
            Err(Error::NotTopLevel(id("stray")))
        );
        let dropped = layout.drop_out_of_standing().unwrap();
        assert_eq!(
            dropped,
            [crate::test_support::tab_fixtures::editor("stray")]
        );
        assert_eq!(layout, sample(), "back to what stands");
    }
}
