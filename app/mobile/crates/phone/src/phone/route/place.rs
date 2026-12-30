use serde::{Deserialize, Serialize};
use stage::Page;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub enum Place {
    #[default]
    Threads,
    Thread,
    Code,
    Files,
}

impl From<Page> for Place {
    fn from(page: Page) -> Self {
        match page {
            Page::Threads => Self::Threads,
            Page::Thread => Self::Thread,
            Page::Code => Self::Code,
            Page::Files => Self::Files,
        }
    }
}

impl From<Place> for Page {
    fn from(place: Place) -> Self {
        match place {
            Place::Threads => Self::Threads,
            Place::Thread => Self::Thread,
            Place::Code => Self::Code,
            Place::Files => Self::Files,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn every_page_has_a_place_that_leads_back_to_it() {
        for page in Page::ALL {
            assert_eq!(Page::from(Place::from(page)), page);
        }
    }
}
