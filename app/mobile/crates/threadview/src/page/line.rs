use sidebar::Intent;
use ui::IconName;

use crate::page::tally::Tally;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum Line {
    Title {
        name: String,
        route: String,
    },
    Heading {
        at: usize,
    },
    Folder {
        at: usize,
        indent: u8,
        tally: Tally,
    },
    Thread {
        at: usize,
        indent: u8,
    },
    Gone {
        at: usize,
        indent: u8,
    },
    Note(String),
    Press {
        id: &'static str,
        label: &'static str,
        icon: IconName,
        intent: Box<Intent>,
    },
    Loading,
}

const TITLE: f32 = 80.0;
const HEADING: f32 = 50.0;
const FOLDER: f32 = 58.0;
const ROW: f32 = 54.0;
const NOTE: f32 = 24.0;

impl Line {
    pub(crate) fn height(
        &self,
        measured: impl Fn(&str) -> f32,
    ) -> f32 {
        match self {
            Self::Title { .. } => TITLE,
            Self::Heading { .. } => HEADING,
            Self::Folder { .. } => FOLDER,
            Self::Note(text) => NOTE + measured(text),
            _ => ROW,
        }
    }

    pub(crate) fn indent(&self) -> u8 {
        match self {
            Self::Folder { indent, .. }
            | Self::Thread { indent, .. }
            | Self::Gone { indent, .. } => *indent,
            _ => 0,
        }
    }

    pub(crate) fn row(&self) -> Option<usize> {
        match self {
            Self::Heading { at }
            | Self::Folder { at, .. }
            | Self::Thread { at, .. }
            | Self::Gone { at, .. } => Some(*at),
            _ => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const FINGER: f32 = 44.0;

    #[test]
    fn everything_one_can_press_is_high_enough_for_a_finger() {
        let cases = [
            Line::Heading { at: 0 },
            Line::Gone { at: 0, indent: 0 },
            Line::Press {
                id: "new-space",
                icon: IconName::Plus,
                label: "New space",
                intent: Box::new(Intent::StartCreateSpace),
            },
        ];
        for line in cases {
            assert!(line.height(|_| 0.0) > FINGER, "{line:?}");
        }
    }
}
