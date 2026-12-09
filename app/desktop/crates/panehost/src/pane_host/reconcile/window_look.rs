use protocol::{Breakpoint, ShellFrame, ThemeTokens};
use webview::Color;

#[derive(Debug, Clone, Default, PartialEq)]
pub struct WindowLook {
    pub theme: Option<ThemeTokens>,
    pub background: Option<Color>,
    pub breakpoints: Option<Vec<Breakpoint>>,
}

impl WindowLook {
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

    pub(crate) fn recolour_since(
        &self,
        before: &Self,
    ) -> Option<Color> {
        self.background
            .filter(|color| before.background != Some(*color))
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
            assert_eq!(wide().recolour_since(&before), colour, "{what}");
        }
    }
}
