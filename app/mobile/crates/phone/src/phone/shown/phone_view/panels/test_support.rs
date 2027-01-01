use gpui::{TestAppContext, px};
use sheet::{Control, Request, Sheet};

use crate::phone::route::Route;
use crate::phone::shown::test_support::opened::{Opened, open};

pub(crate) const SETTINGS_KEY: &str = r#"{"kind":"shortcut","id":"settings"}"#;

pub(crate) fn at_home(cx: &mut TestAppContext) -> Opened {
    open(cx, (Route::default(), px(402.0)))
}

pub(crate) fn sheet(opened: &Opened) -> Option<Sheet> {
    let sheet = opened.spoken.last(|said| match said {
        Request::Show { sheet, .. } | Request::Change { sheet, .. } => Some(Some(sheet.clone())),
        Request::Close { .. } | Request::CloseSheets => Some(None),
        _ => None,
    });
    sheet.flatten()
}

pub(crate) fn pages(opened: &Opened) -> Vec<String> {
    let Some(Sheet::Settings(settings)) = sheet(opened) else {
        return Vec::new();
    };
    settings.pages.into_iter().map(|page| page.id).collect()
}

pub(crate) fn theme_row(opened: &Opened) -> Option<String> {
    let Some(Sheet::Settings(settings)) = sheet(opened) else {
        return None;
    };
    let sections = settings.pages.into_iter().flat_map(|page| page.sections);
    let mut rows = sections.flat_map(|section| section.rows);
    let row = rows.find(|row| row.id == "root:theme")?;
    row.controls.into_iter().find_map(|control| match control {
        Control::Open { text, .. } => text,
        _ => None,
    })
}

pub(crate) fn theme_title(opened: &Opened) -> Option<String> {
    match sheet(opened) {
        Some(Sheet::Theme(theme)) => Some(theme.title),
        _ => None,
    }
}
