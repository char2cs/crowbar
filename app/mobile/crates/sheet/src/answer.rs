pub(crate) mod device_trait;
pub(crate) mod keyboard_holder;
pub(crate) mod picked_file;
pub(crate) mod value;

use serde::{Deserialize, Serialize};

use crate::answer::device_trait::DeviceTrait;
use crate::answer::keyboard_holder::KeyboardHolder;
use crate::answer::picked_file::PickedFile;
use crate::answer::value::Value;
use crate::request::scheme::Scheme;
use crate::shape::frame::Frame;
use crate::shape::insets::Insets;
use crate::shape::phase::Phase;
use crate::shape::point::Point;
use crate::shape::reach::Reach;
use crate::sheet::theme::theme_step::ThemeStep;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(
    tag = "kind",
    rename_all = "camelCase",
    rename_all_fields = "camelCase"
)]
pub enum Answer {
    Closed {
        id: String,
    },
    PickModel {
        provider: String,
        model: String,
    },
    PickEffort {
        effort: String,
    },
    PickPermission {
        permission: String,
    },
    PickPlace {
        place: String,
    },
    RetryPlaces,
    AddFrom {
        source: String,
    },
    AddFiles {
        files: Vec<PickedFile>,
    },
    RemoveFile {
        file: String,
    },
    RetryFile {
        file: String,
    },
    Attach,
    Set {
        id: String,
        value: Value,
    },
    Press {
        id: String,
    },
    LeavePage {
        page: String,
    },
    MoveRow {
        section: String,
        row: String,
        to: u32,
    },
    MoveDot {
        dot: u32,
        at: Point,
        phase: Phase,
    },
    SetStrength {
        strength: f32,
        phase: Phase,
    },
    SetDepth {
        depth: f32,
        phase: Phase,
    },
    PickTexture {
        texture: String,
    },
    PickSwatch {
        swatch: u32,
    },
    PickScheme {
        scheme: Scheme,
    },
    StepTheme {
        step: ThemeStep,
    },
    PickEntry {
        menu: String,
        entry: String,
    },
    PressButton {
        alert: String,
        button: String,
        text: Option<String>,
    },
    FindRow {
        at: Point,
    },
    FindElements,
    Carry {
        row: String,
        at: Point,
        phase: Phase,
    },
    Landed,
    FindSwipe {
        at: Point,
        movement: Point,
        across: Reach,
        along: Reach,
    },
    Slide {
        at: Point,
        travelled: Point,
        speed: Point,
        phase: Phase,
    },
    ReadCode {
        text: String,
    },
    CameraRefused,
    Picture {
        id: String,
        file: PickedFile,
    },
    NewThread,
    OpenRunning {
        row: String,
    },
    HoldRunning {
        row: String,
        frame: Frame,
    },
    SeekRunning {
        text: String,
    },
    RunningStands {
        height: f32,
        raised: bool,
    },
    Escape,
    ScrollToTop,
    PressHeaderButton {
        id: String,
    },
    DismissNote {
        id: String,
    },
    Keyboard {
        height: f32,
        duration: f32,
        curve: u8,
        holder: KeyboardHolder,
    },
    KeyboardPutAway,
    Surroundings {
        safe_area: Insets,
        dark: bool,
        text_scale: f32,
        traits: Vec<DeviceTrait>,
    },
    Leave,
    Return,
    Shortcut {
        id: String,
    },
    MenuClosed {
        menu: String,
    },
}

impl Answer {
    pub fn from_json(json: &str) -> Result<Self, serde_json::Error> {
        serde_json::from_str(json)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::ANSWERED;

    #[test]
    fn the_file_has_a_full_example_of_every_answer_and_of_what_it_is_made_of() {
        for (name, agrees) in ANSWERED {
            agrees(name);
        }
    }

    #[test]
    fn an_answer_is_read_by_its_kind_and_anything_else_is_refused() {
        let id = "sheet-1".to_owned();
        let press = Answer::Press {
            id: "theme".to_owned(),
        };
        let cases = [
            (
                r#"{"kind":"closed","id":"sheet-1"}"#,
                Some(Answer::Closed { id }),
            ),
            (r#"{"kind":"closed"}"#, None),
            (r#"{"kind":"press","id":"theme"}"#, Some(press)),
            (r#"{"kind":"findElements"}"#, Some(Answer::FindElements)),
            (r#"{"kind":"press"}"#, None),
            (r#"{"kind":"unheard"}"#, None),
            (r#"{"id":"theme"}"#, None),
            ("closed", None),
        ];
        for (json, expected) in cases {
            assert_eq!(Answer::from_json(json).ok(), expected, "{json}");
        }
    }
}
