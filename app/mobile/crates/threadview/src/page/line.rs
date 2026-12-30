use sidebar::Intent;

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
        label: &'static str,
        intent: Box<Intent>,
    },
    Loading,
}

const TITLE: f32 = 80.0;
const HEADING: f32 = 50.0;
const FOLDER: f32 = 58.0;
const ROW: f32 = 54.0;
const NOTE: f32 = 44.0;
const LONG_NOTE: f32 = 66.0;
const LONG_FROM: usize = 44;

impl Line {
    pub(crate) fn height(&self) -> f32 {
        match self {
            Self::Title { .. } => TITLE,
            Self::Heading { .. } => HEADING,
            Self::Folder { .. } => FOLDER,
            Self::Note(text) if text.chars().count() > LONG_FROM => LONG_NOTE,
            Self::Note(_) => NOTE,
            _ => ROW,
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
                label: "New space",
                intent: Box::new(Intent::StartCreateSpace),
            },
        ];
        for line in cases {
            assert!(line.height() > FINGER, "{line:?}");
        }
    }

    #[test]
    fn a_line_that_wraps_takes_two_lines() {
        let short = Line::Note("No threads yet.".to_owned());
        let long =
            Line::Note("Turn the computer on, or check that Crowbar is running there.".to_owned());
        assert!(long.height() > short.height());
    }
}
