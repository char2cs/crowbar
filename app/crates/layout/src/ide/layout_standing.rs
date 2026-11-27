use crate::error::{Error, Result};
use crate::layout::Layout;
use crate::layout::tab::Tab;

impl Layout {
    pub(crate) fn check_standing(&self) -> Result<()> {
        let breaking = self.tabs.iter().flat_map(Tab::out_of_standing).next();
        breaking.map_or(Ok(()), |pane| Err(Error::NotTopLevel(pane)))
    }

    pub(crate) fn drop_out_of_standing(&mut self) -> Result<()> {
        let mut emptied = Vec::new();
        for tab in &mut self.tabs {
            emptied.extend(tab.drop_out_of_standing()?);
        }
        self.tabs.retain(|tab| !emptied.contains(&tab.id()));
        self.shown.retain(|_, shown| !emptied.contains(shown));
        Ok(())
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
        let beside = crate::tree::placement::Placement {
            target: id("c"),
            edge: crate::tree::edge::Edge::Right,
        };
        tab.open(alone, Some(beside)).unwrap();
        assert_eq!(
            layout.check_standing(),
            Err(Error::NotTopLevel(id("stray")))
        );
        layout.drop_out_of_standing().unwrap();
        assert_eq!(layout, sample(), "back to what stands");
    }
}
