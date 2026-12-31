use gpui::{TestAppContext, px};
use sheet::{Request, Sheet};

use crate::phone::route::Route;
use crate::phone::shown::test_support::opened::{Opened, open};

pub(crate) const SETTINGS_KEY: &str = r#"{"kind":"shortcut","id":"settings"}"#;

pub(crate) fn at_home(cx: &mut TestAppContext) -> Opened {
    open(cx, (Route::default(), px(402.0)))
}

pub(crate) fn sheet(opened: &Opened) -> Option<Sheet> {
    let sheet = opened.spoken.last(|said| match said {
        Request::Show { sheet, .. } | Request::Change { sheet, .. } => Some(Some(sheet.clone())),
        Request::Close { .. } => Some(None),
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

pub(crate) fn theme_title(opened: &Opened) -> Option<String> {
    match sheet(opened) {
        Some(Sheet::Theme(theme)) => Some(theme.title),
        _ => None,
    }
}
