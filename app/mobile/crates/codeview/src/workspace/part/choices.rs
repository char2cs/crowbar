use browser::SearchEngine;
use ui::Theme;

#[derive(Debug, Clone)]
pub struct Choices {
    pub open_limit: usize,
    pub saves_by_itself: bool,
    pub engine: SearchEngine,
    pub terminal: terminalview::Settings,
}

impl Default for Choices {
    fn default() -> Self {
        Self {
            open_limit: panehost::limit(None),
            saves_by_itself: false,
            engine: SearchEngine::DuckDuckGo,
            terminal: terminalview::Settings::default(),
        }
    }
}

impl Choices {
    pub(crate) fn wearing(
        self,
        theme: Theme,
    ) -> Self {
        let terminal = terminalview::Settings {
            font_family: theme.mono_family().to_owned(),
            ..self.terminal
        };
        Self { terminal, ..self }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_phone_that_was_told_nothing_does_what_a_new_desktop_does() {
        let choices = Choices::default();
        assert_eq!(choices.open_limit, 10);
        assert!(!choices.saves_by_itself, "the person saves");
        assert!(matches!(choices.engine, SearchEngine::DuckDuckGo));
    }
}
