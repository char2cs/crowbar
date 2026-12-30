use serde::{Deserialize, Serialize};

use crate::part::button::Button;
use crate::part::choice::Choice;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(tag = "kind", rename_all = "camelCase")]
pub enum Control {
    Switch {
        id: String,
        label: String,
        on: bool,
        enabled: bool,
    },
    Select {
        id: String,
        label: String,
        choices: Vec<Choice>,
        chosen: Option<String>,
    },
    Segmented {
        id: String,
        label: String,
        choices: Vec<Choice>,
        chosen: Option<String>,
    },
    Number {
        id: String,
        label: String,
        value: f64,
        least: f64,
        most: f64,
        step: f64,
    },
    Text {
        id: String,
        label: String,
        text: String,
        placeholder: Option<String>,
    },
    Texts {
        id: String,
        label: String,
        texts: Vec<String>,
        placeholder: Option<String>,
    },
    Readout {
        text: String,
    },
    Mark {
        label: String,
        on: bool,
    },
    Button {
        button: Button,
    },
    Open {
        id: String,
        text: Option<String>,
    },
}
