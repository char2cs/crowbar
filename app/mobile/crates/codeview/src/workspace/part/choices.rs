use browser::SearchEngine;
use editorview::NewFileName;
use settings::Value;
use ui::Theme;

const OPEN_LIMIT: &str = "maxOpenTabs";
const AUTO_SAVE: &str = "autoSave";
const FONT_SIZE: (&str, f64) = ("fontSize", 13.5);
const LINE_HEIGHT: (&str, f64) = ("editorLineHeight", 1.7);

#[derive(Debug, Clone)]
pub struct Choices {
    pub open_limit: usize,
    pub saves_by_itself: bool,
    pub engine: SearchEngine,
    pub terminal: terminalview::Settings,
    pub editor: editorview::Settings,
}

impl Default for Choices {
    fn default() -> Self {
        Self {
            open_limit: panehost::limit(None),
            saves_by_itself: false,
            engine: SearchEngine::DuckDuckGo,
            terminal: terminalview::Settings::default(),
            editor: editor(|_| None),
        }
    }
}

impl Choices {
    #[must_use]
    pub fn read(read: impl Fn(&str) -> Option<Value>) -> Self {
        let text = |key: &str| read(key)?.as_text().map(str::to_owned);
        let saves = read(AUTO_SAVE).and_then(|value| value.as_bool());
        Self {
            open_limit: panehost::limit(read(OPEN_LIMIT).and_then(|value| value.as_number())),
            saves_by_itself: saves.unwrap_or_default(),
            engine: SearchEngine::stored(text),
            terminal: terminalview::Settings::read(&read),
            editor: editor(read),
        }
    }

    pub(crate) fn wearing(
        self,
        theme: Theme,
    ) -> Self {
        let terminal = terminalview::Settings {
            font_family: theme.mono_family().to_owned(),
            typing: terminalview::Typing::OnScreen,
            ..self.terminal
        };
        let editor = editorview::Settings {
            new_file_name: NewFileName::Plain,
            ..self.editor
        };
        Self {
            terminal,
            editor,
            ..self
        }
    }
}

fn editor(read: impl Fn(&str) -> Option<Value>) -> editorview::Settings {
    editorview::Settings::read(|key| read(key).or_else(|| own(key)))
}

fn own(key: &str) -> Option<Value> {
    let own = [FONT_SIZE, LINE_HEIGHT];
    let found = own.into_iter().find(|(name, _)| *name == key);
    found.map(|(_, value)| Value::Number(value))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn what_the_person_chose_is_read_and_the_rest_stays() {
        let choices = Choices::read(|key| match key {
            OPEN_LIMIT | "tabSize" => Some(Value::Number(4.0)),
            AUTO_SAVE => Some(Value::Bool(true)),
            "browserSearchEngine" => Some(Value::Text("brave".to_owned())),
            "terminalFontSize" => Some(Value::Number(18.0)),
            _ => None,
        });
        assert_eq!((choices.open_limit, choices.editor.tab_size), (4, 4));
        assert!(choices.saves_by_itself);
        assert_eq!(choices.engine, SearchEngine::Brave);
        assert!((choices.terminal.font_size - 18.0).abs() < f32::EPSILON);
        assert_eq!(
            Choices::read(|_| None).open_limit,
            Choices::default().open_limit
        );
    }

    #[test]
    fn source_is_set_as_the_phone_draws_it_until_the_person_chose_otherwise() {
        let chosen = |size| move |key: &str| (key == "fontSize").then_some(Value::Number(size));
        let cases = [
            (Choices::default(), 13.5, 23.0),
            (Choices::read(|_| None), 13.5, 23.0),
            (Choices::read(chosen(14.0)), 14.0, 24.0),
            (Choices::read(chosen(20.0)), 20.0, 34.0),
        ];
        for (choices, size, row) in cases {
            let editor = choices.editor;
            assert!((editor.font_size - size).abs() < f32::EPSILON, "{editor:?}");
            assert_eq!(f32::from(editor.row_height()), row, "{editor:?}");
        }
    }

    #[test]
    fn a_phone_that_was_told_nothing_does_what_a_new_desktop_does_in_its_own_look() {
        let choices = Choices::default();
        assert_eq!(choices.open_limit, 10);
        assert!(!choices.saves_by_itself, "the person saves");
        assert!(matches!(choices.engine, SearchEngine::DuckDuckGo));
        let worn = choices.wearing(Theme::default());
        assert_eq!(worn.editor.new_file_name, NewFileName::Plain);
    }
}
