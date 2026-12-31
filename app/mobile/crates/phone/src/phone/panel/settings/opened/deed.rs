use settings::{ButtonSpec, RecordAction, Review, Row};

use crate::phone::panel::settings::opened::place::Place;
use crate::phone::panel::settings::opened::record_name::RecordName;
use crate::phone::panel::settings::settings_event::SettingsEvent;

#[derive(Debug, Clone)]
pub(in crate::phone::panel::settings) enum Deed {
    Go(Place),
    Back,
    Leave(SettingsEvent),
    Mode,
    Row(Box<Row>),
    Reset(Box<Row>),
    ClearChord(String),
    Button(Box<ButtonSpec>),
    Flag(RecordName, String),
    Carry(RecordName),
    Run(RecordName, Box<RecordAction>),
    Rename(RecordName, String),
    Retry(String),
    Accept(String, Box<Review>),
}
