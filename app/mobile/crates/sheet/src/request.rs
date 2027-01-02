pub(crate) mod alert;
pub(crate) mod field;
pub(crate) mod glass;
pub(crate) mod palette;
pub(crate) mod row;
pub(crate) mod scheme;
pub(crate) mod tick;

use serde::{Deserialize, Serialize};

use crate::part::button::Button;
use crate::part::button::glass_button::GlassButton;
use crate::part::element::Element;
use crate::part::entry::Entry;
use crate::part::group::Group;
use crate::part::keyboard::shortcut::Shortcut;
use crate::request::alert::Alert;
use crate::request::glass::capsule::Capsule;
use crate::request::glass::note::Note;
use crate::request::glass::running::Running;
use crate::request::glass::running::running_place::RunningPlace;
use crate::request::palette::Palette;
use crate::request::row::drop_operation::DropOperation;
use crate::request::row::held_row::HeldRow;
use crate::request::scheme::Scheme;
use crate::request::tick::Tick;
use crate::shape::color::Color;
use crate::shape::frame::Frame;
use crate::sheet::Sheet;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(
    tag = "kind",
    rename_all = "camelCase",
    rename_all_fields = "camelCase"
)]
pub enum Request {
    Show {
        id: String,
        sheet: Sheet,
    },
    Change {
        id: String,
        sheet: Sheet,
    },
    Close {
        id: String,
    },
    Menu {
        id: String,
        anchor: Frame,
        groups: Vec<Group<Entry>>,
    },
    Row {
        row: Option<HeldRow>,
    },
    Drop {
        operation: DropOperation,
        frame: Option<Frame>,
    },
    Elements {
        times_at_rest: u64,
        items: Vec<Element>,
    },
    ScreenChanged,
    Swipe {
        begins: bool,
    },
    Alert(Alert),
    Share {
        path: String,
        anchor: Frame,
    },
    Camera {
        frame: Frame,
        target: Frame,
        corner: f32,
        ink: Color,
    },
    CloseSheets,
    CloseCamera,
    PickPicture {
        id: String,
        types: Vec<String>,
        max_bytes: u64,
    },
    DropFiles {
        paths: Vec<String>,
    },
    NewThread {
        title: String,
        frame: Frame,
    },
    HideNewThread,
    Running(Running),
    PlaceRunning(RunningPlace),
    HideRunning,
    HeaderButtons {
        buttons: Vec<GlassButton>,
    },
    Capsule(Capsule),
    HideCapsule,
    Notes {
        notes: Vec<Note>,
    },
    Announce {
        text: String,
    },
    Tick {
        tick: Tick,
    },
    Shortcuts {
        items: Vec<Shortcut>,
    },
    Keys {
        items: Vec<Button>,
    },
    HideKeyboard,
    LookUp {
        term: String,
    },
    OpenIosSettings,
    Look {
        scheme: Scheme,
        colors: Palette,
    },
}

impl Request {
    pub fn to_json(&self) -> Result<String, serde_json::Error> {
        serde_json::to_string(self)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::{ANSWERED, ASKED, names_in_the_file};

    #[test]
    fn the_file_has_a_full_example_of_every_request_and_of_what_it_is_made_of() {
        for (name, agrees) in ASKED {
            agrees(name);
        }
    }

    #[test]
    fn the_file_lists_nothing_that_is_not_compared() {
        let compared = ASKED.iter().chain(&ANSWERED);
        let mut names: Vec<_> = compared.map(|(name, _)| *name).collect();
        names.sort_unstable();
        assert_eq!(names_in_the_file(), names);
    }

    #[test]
    fn a_request_is_written_with_its_kind_first() {
        let id = "sheet-1".to_owned();
        let cases = [
            (Request::Close { id }, r#"{"kind":"close","id":"sheet-1"}"#),
            (Request::Row { row: None }, r#"{"kind":"row","row":null}"#),
            (Request::HideKeyboard, r#"{"kind":"hideKeyboard"}"#),
            (Request::OpenIosSettings, r#"{"kind":"openIosSettings"}"#),
            (
                Request::Tick {
                    tick: Tick::Refusal,
                },
                r#"{"kind":"tick","tick":"refusal"}"#,
            ),
        ];
        for (request, expected) in cases {
            assert_eq!(request.to_json().unwrap(), expected, "{request:?}");
        }
    }
}
