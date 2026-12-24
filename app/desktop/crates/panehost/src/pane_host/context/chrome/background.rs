use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::context::chrome::page_grounds::PageGrounds;

impl PaneHost {
    pub fn set_background(
        &mut self,
        grounds: PageGrounds,
    ) -> Result<()> {
        if !self.factory.set_background(grounds) {
            return Ok(());
        }
        self.panes
            .values()
            .filter_map(|runtime| Some((self.pool.get(runtime.slot?)?, runtime.surface)))
            .filter(|(slot, _)| slot.kind != webview::Kind::Browser)
            .try_for_each(|(slot, surface)| slot.handle.set_background(grounds.behind(surface)))?;
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use webview::{Call, Color};

    use super::*;
    use crate::pane_host::panel::sidebar_panel::SidebarPanel;
    use crate::test_support::*;

    const SURFACE: Color = Color {
        red: 250,
        green: 250,
        blue: 250,
        alpha: 255,
    };

    const COLUMN: Color = Color {
        red: 20,
        green: 20,
        blue: 20,
        alpha: 255,
    };

    const GROUNDS: PageGrounds = PageGrounds {
        pane: SURFACE,
        sidebar: COLUMN,
    };

    fn panel() -> SidebarPanel {
        SidebarPanel {
            extension: "git".into(),
            panel: "changes".into(),
            entry: "ui/changes.html".into(),
            thread_id: None,
            folder_id: None,
        }
    }

    fn born(f: &Fixture) -> Vec<Option<Color>> {
        f.mock
            .calls()
            .iter()
            .filter_map(|call| match call {
                Call::Create { background, .. } => Some(*background),
                _ => None,
            })
            .collect()
    }

    #[test]
    fn a_sidebar_panel_s_view_is_born_in_the_colour_of_the_column() {
        let mut f = fixture();
        f.host.set_background(GROUNDS).unwrap();
        f.sync_panel(Some(panel()));
        assert_eq!(born(&f), vec![Some(COLUMN)]);
    }

    #[test]
    fn a_theme_change_paints_a_live_sidebar_panel_in_the_colour_of_the_column() {
        let mut f = fixture();
        f.sync_panel(Some(panel()));
        f.host.set_background(GROUNDS).unwrap();
        assert_eq!(backgrounds(&f), vec![COLUMN]);
    }

    fn backgrounds(f: &Fixture) -> Vec<Color> {
        f.mock
            .calls()
            .iter()
            .filter_map(|call| match call {
                Call::SetBackground { color, .. } => Some(*color),
                _ => None,
            })
            .collect()
    }

    #[test]
    fn a_theme_change_recolours_the_views_that_already_exist() {
        let mut f = fixture();
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        f.host.set_background(GROUNDS).unwrap();
        f.host.set_background(GROUNDS).unwrap();
        assert_eq!(backgrounds(&f), vec![SURFACE], "the one live view, once");
    }

    #[test]
    fn a_view_created_after_the_theme_is_known_is_born_in_its_colour() {
        let mut f = fixture();
        f.host.set_background(GROUNDS).unwrap();
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        assert!(
            matches!(
                f.mock.calls().first(),
                Some(Call::Create { background: Some(born), .. }) if *born == SURFACE
            ),
            "{:?}",
            f.mock.calls()
        );
    }
}
