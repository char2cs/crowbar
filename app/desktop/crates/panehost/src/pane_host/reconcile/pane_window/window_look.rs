use protocol::{Breakpoint, ShellFrame, ThemeTokens};
use webview::Color;

use crate::catalog::Surface;
use crate::pane_host::reconcile::Ground;

#[derive(Debug, Clone, Default, PartialEq)]
pub struct WindowLook {
    pub theme: Option<ThemeTokens>,
    pub tab_theme: Option<ThemeTokens>,
    pub background: Option<Color>,
    pub sidebar_background: Option<Color>,
    pub breakpoints: Option<Vec<Breakpoint>>,
}

impl WindowLook {
    pub(crate) fn on(
        self,
        ground: Ground,
    ) -> Self {
        let own = self.tab_theme.clone().filter(|_| ground == Ground::Tabs);
        Self {
            theme: own.or(self.theme),
            ..self
        }
    }

    pub(crate) fn frames_since(
        &self,
        before: &Self,
    ) -> Vec<ShellFrame> {
        let theme = self
            .theme
            .clone()
            .filter(|tokens| before.theme.as_ref() != Some(tokens))
            .map(|tokens| ShellFrame::Theme { tokens });
        let breakpoints = self
            .breakpoints
            .clone()
            .filter(|cleared| before.breakpoints.as_ref() != Some(cleared))
            .map(|cleared| ShellFrame::Breakpoints { cleared });
        theme.into_iter().chain(breakpoints).collect()
    }

    pub(crate) fn behind(
        &self,
        surface: Option<Surface>,
    ) -> Option<Color> {
        match surface {
            Some(Surface::SidebarColumn) => self.sidebar_background,
            Some(Surface::IdeTab | Surface::View) | None => self.background,
        }
    }

    pub(crate) fn recolour_since(
        &self,
        before: &Self,
        surface: Option<Surface>,
    ) -> Option<Color> {
        self.behind(surface)
            .filter(|color| before.behind(surface) != Some(*color))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const DARK: Color = Color {
        red: 10,
        green: 10,
        blue: 10,
        alpha: 255,
    };

    fn wide() -> WindowLook {
        WindowLook {
            background: Some(DARK),
            breakpoints: Some(vec![Breakpoint::Sm, Breakpoint::Lg]),
            ..WindowLook::default()
        }
    }

    #[test]
    fn only_what_changed_since_the_look_a_page_wore_is_sent_again() {
        let narrow = WindowLook {
            breakpoints: Some(vec![Breakpoint::Sm]),
            ..wide()
        };
        let cleared = ShellFrame::Breakpoints {
            cleared: vec![Breakpoint::Sm, Breakpoint::Lg],
        };
        let cases = [
            ("a new page", WindowLook::default(), 1, Some(DARK)),
            ("the same look", wide(), 0, None),
            ("a narrower window", narrow, 1, None),
        ];
        for (what, before, frames, colour) in cases {
            let sent = wide().frames_since(&before);
            assert_eq!(sent.len(), frames, "{what}");
            let all_breakpoints = sent.iter().all(|frame| frame == &cleared);
            assert!(all_breakpoints, "{what}: {sent:?}");
            assert_eq!(wide().recolour_since(&before, None), colour, "{what}");
        }
    }

    const COLUMN: Color = Color {
        red: 20,
        green: 20,
        blue: 20,
        alpha: 255,
    };

    const SURFACES: [(Option<Surface>, Color); 4] = [
        (Some(Surface::SidebarColumn), COLUMN),
        (Some(Surface::IdeTab), DARK),
        (Some(Surface::View), DARK),
        (None, DARK),
    ];

    #[test]
    fn only_a_page_of_the_sidebar_column_stands_on_the_sidebar_s_ground() {
        let look = WindowLook {
            sidebar_background: Some(COLUMN),
            ..wide()
        };
        for (surface, color) in SURFACES {
            assert_eq!(look.behind(surface), Some(color), "{surface:?}");
        }
    }
}
