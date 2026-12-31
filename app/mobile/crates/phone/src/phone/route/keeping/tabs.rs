use std::io;

use layout::Layout;

use crate::phone::route::keeping::keeper::Keeper;
use crate::phone::route::keeping::kept::Kept;

pub fn keep_tabs(
    keeper: &dyn Keeper,
    tabs: Vec<u8>,
) {
    let text = String::from_utf8(tabs).map_err(io::Error::other);
    if let Err(error) = text.and_then(|text| keeper.write(Kept::Tabs, &text)) {
        tracing::warn!(%error, "the tabs could not be kept");
    }
}

#[must_use]
pub fn kept_tabs(keeper: &dyn Keeper) -> Layout {
    let text = match keeper.read(Kept::Tabs) {
        Ok(text) => text,
        Err(error) => {
            tracing::warn!(%error, "the last tabs could not be read");
            return Layout::default();
        },
    };
    let Some(text) = text else {
        return Layout::default();
    };
    let restored = layout::load(text.as_bytes());
    restored.map_or_else(
        |error| {
            tracing::warn!(%error, "the last tabs are not what this app knows");
            Layout::default()
        },
        |restored| restored.layout().clone(),
    )
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::phone::shown::test_support::shelf::Shelf;

    #[test]
    fn tabs_that_cannot_be_read_are_none() {
        for text in [None, Some(""), Some("no json"), Some("{}")] {
            let shelf = Shelf::holding(Kept::Tabs, text);
            assert_eq!(kept_tabs(&shelf), Layout::default(), "{text:?}");
        }
    }
}
