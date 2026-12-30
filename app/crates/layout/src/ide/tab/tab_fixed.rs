use protocol::PaneId;

use crate::error::{Error, Result};
use crate::layout::Layout;
use crate::layout::tab::Tab;

impl Tab {
    pub(crate) fn check_loose(
        &self,
        pane: &PaneId,
    ) -> Result<()> {
        let fixed = self.group_of(pane).and_then(|group| group.fixed());
        (fixed != Some(pane))
            .then_some(())
            .ok_or_else(|| Error::Fixed(pane.clone()))
    }
}

impl Layout {
    pub(crate) fn check_loose(
        &self,
        pane: &PaneId,
    ) -> Result<()> {
        self.tab_of(pane)
            .map_or(Ok(()), |tab| tab.check_loose(pane))
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::layout::command::Command;
    use crate::test_support::group_fixtures::{apply, fixture};
    use crate::test_support::tab_fixtures::id;

    #[test]
    fn only_the_fixed_pane_of_a_group_is_held() {
        let mut layout = fixture();
        apply(&mut layout, Command::FixPane { pane: id("b") });
        let cases = [
            ("b", Err(Error::Fixed(id("b")))),
            ("a", Ok(())),
            ("A", Ok(())),
            ("zz", Ok(())),
        ];
        for (name, expected) in cases {
            assert_eq!(layout.check_loose(&id(name)), expected, "{name}");
        }
    }
}
