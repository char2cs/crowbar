use webview::Color;

use crate::catalog::Surface;

#[derive(Debug, Default, Clone, Copy, PartialEq, Eq)]
pub(crate) struct PageGrounds {
    pub(crate) pane: Option<Color>,
    pub(crate) sidebar: Option<Color>,
}

impl PageGrounds {
    pub(crate) fn behind(
        self,
        surface: Option<Surface>,
    ) -> Option<Color> {
        match surface {
            Some(Surface::SidebarColumn) => self.sidebar,
            Some(Surface::IdeTab | Surface::View) | None => self.pane,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const PANE: Color = Color {
        red: 1,
        green: 1,
        blue: 1,
        alpha: 255,
    };

    const SIDEBAR: Color = Color {
        red: 2,
        green: 2,
        blue: 2,
        alpha: 255,
    };

    const CASES: [(Option<Surface>, Color); 4] = [
        (Some(Surface::SidebarColumn), SIDEBAR),
        (Some(Surface::IdeTab), PANE),
        (Some(Surface::View), PANE),
        (None, PANE),
    ];

    #[test]
    fn only_a_page_of_the_sidebar_column_stands_on_the_sidebar_s_ground() {
        let grounds = PageGrounds {
            pane: Some(PANE),
            sidebar: Some(SIDEBAR),
        };
        for (surface, color) in CASES {
            assert_eq!(grounds.behind(surface), Some(color), "{surface:?}");
        }
    }
}
