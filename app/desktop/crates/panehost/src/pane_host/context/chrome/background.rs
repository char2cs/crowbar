use webview::Color;

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::context::chrome::page_grounds::PageGrounds;

impl PaneHost {
    pub fn set_background(
        &mut self,
        color: Color,
    ) -> Result<()> {
        let grounds = PageGrounds {
            pane: Some(color),
            ..self.factory.grounds()
        };
        self.paint(grounds)
    }

    pub fn set_sidebar_background(
        &mut self,
        color: Color,
    ) -> Result<()> {
        let grounds = PageGrounds {
            sidebar: Some(color),
            ..self.factory.grounds()
        };
        self.paint(grounds)
    }

    fn paint(
        &mut self,
        grounds: PageGrounds,
    ) -> Result<()> {
        let held = self.factory.set_grounds(grounds);
        let views = self.panes.values().filter_map(|runtime| {
            let slot = self.pool.get(runtime.slot?)?;
            Some((slot, runtime.surface))
        });
        views
            .filter(|(slot, _)| slot.kind != webview::Kind::Browser)
            .filter(|(_, surface)| grounds.behind(*surface) != held.behind(*surface))
            .filter_map(|(slot, surface)| Some((slot, grounds.behind(surface)?)))
            .try_for_each(|(slot, color)| slot.handle.set_background(color))?;
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use webview::Call;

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

    type PanelCase = (&'static str, bool, Option<Color>, &'static [Color]);

    const PANEL_CASES: [PanelCase; 2] = [
        ("born under a known colour", false, Some(COLUMN), &[]),
        ("live when the colour arrives", true, None, &[COLUMN]),
    ];

    fn colour_both(f: &mut Fixture) {
        f.host.set_background(SURFACE).unwrap();
        f.host.set_sidebar_background(COLUMN).unwrap();
    }

    #[test]
    fn a_sidebar_panel_s_view_stands_in_the_colour_of_the_column() {
        for (name, mounted_first, born_in, repainted) in PANEL_CASES {
            let mut f = fixture();
            f.sync_panel(mounted_first.then(panel));
            colour_both(&mut f);
            f.sync_panel(Some(panel()));
            let painted = (born(&f), backgrounds(&f));
            assert_eq!(painted, (vec![born_in], repainted.to_vec()), "{name}");
        }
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
        f.host.set_background(SURFACE).unwrap();
        f.host.set_background(SURFACE).unwrap();
        assert_eq!(backgrounds(&f), vec![SURFACE], "the one live view, once");
    }

    #[test]
    fn a_view_created_after_the_theme_is_known_is_born_in_its_colour() {
        let mut f = fixture();
        f.host.set_background(SURFACE).unwrap();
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
