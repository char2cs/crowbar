pub(crate) mod alert;
pub(crate) mod field;
pub(crate) mod held_row;
pub(crate) mod palette;
pub(crate) mod scheme;
pub(crate) mod shared_file;
pub(crate) mod tick;

use serde::{Deserialize, Serialize};

use crate::part::button::Button;
use crate::part::element::Element;
use crate::part::group::Group;
use crate::part::keyboard::shortcut::Shortcut;
use crate::request::alert::Alert;
use crate::request::held_row::HeldRow;
use crate::request::palette::Palette;
use crate::request::scheme::Scheme;
use crate::request::shared_file::SharedFile;
use crate::request::tick::Tick;
use crate::shape::frame::Frame;
use crate::sheet::Sheet;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(tag = "kind", rename_all = "camelCase")]
pub enum Request {
    Show {
        sheet: Sheet,
    },
    Change {
        sheet: Sheet,
    },
    Close,
    Menu {
        id: String,
        anchor: Frame,
        groups: Vec<Group>,
    },
    Row {
        row: Option<HeldRow>,
    },
    Elements {
        rest: u64,
        items: Vec<Element>,
    },
    Swipe {
        begins: bool,
    },
    Alert(Alert),
    Share {
        text: Option<String>,
        link: Option<String>,
        file: Option<SharedFile>,
        anchor: Frame,
    },
    Camera {
        frame: Frame,
        target: Frame,
    },
    CloseCamera,
    NewThread {
        title: String,
        frame: Frame,
    },
    HideNewThread,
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
    OpenSettings,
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

    #[test]
    fn a_request_is_written_with_its_kind_first() {
        let cases = [
            (Request::Close, r#"{"kind":"close"}"#),
            (Request::Row { row: None }, r#"{"kind":"row","row":null}"#),
            (Request::HideKeyboard, r#"{"kind":"hideKeyboard"}"#),
            (Request::OpenSettings, r#"{"kind":"openSettings"}"#),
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
