use std::rc::Rc;

use gpui::{App, AppContext as _, Entity, Window};
use settings::schema_with_extensions;
use settingsview::{SettingsView, ViewConfig};
use store::{SettingsAdapter, SystemFonts};
use ui::InstalledFonts;

use crate::error::{Error, Result};
use crate::panes::surface::content::setting::settings_panes::BuildSettings;
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::data_signal;
use crate::shell::inbox::signal::logged::logged;
use crate::shell::shell_view::compose::assembly::part::shell_parts::ShellParts;
use crate::shell::shell_view::panel::settings::tab::settings_webviews::SettingsWebviews;

const NOT_OPENED: &str = "could not open settings";
const SETTINGS_FILE: &str = "settings.json";

pub(crate) fn open_settings_backend(
    parts: &ShellParts,
    requests: &async_channel::Sender<ShellRequest>,
    cx: &App,
) -> Option<SettingsAdapter> {
    let (signal, _) = data_signal::callbacks(requests, &parts.data_queued);
    let file = parts.preferences_path.with_file_name(SETTINGS_FILE);
    let fonts = InstalledFonts::read(cx);
    let fonts = SystemFonts::beside_ours(&fonts.all, &fonts.monospace);
    let settings = logged(parts.data.settings(file, signal, fonts), NOT_OPENED)?;
    settings.hand_over_themes();
    Some(settings)
}

pub(crate) fn settings_builder(
    backend: Option<SettingsAdapter>,
    webviews: Rc<SettingsWebviews>,
) -> BuildSettings {
    Rc::new(move |window, cx| build_view(backend.as_ref()?, &webviews, window, cx))
}

fn build_view(
    backend: &SettingsAdapter,
    webviews: &Rc<SettingsWebviews>,
    window: &mut Window,
    cx: &mut App,
) -> Option<Entity<SettingsView>> {
    let config = logged(settings_config(backend), NOT_OPENED)?.webviews(Rc::clone(webviews) as _);
    Some(cx.new(|cx| SettingsView::new(config, window, cx)))
}

fn settings_config(backend: &SettingsAdapter) -> Result<ViewConfig> {
    let schema = extension_schema(backend)?;
    let schemas = backend.clone();
    let backend = Rc::new(backend.clone());
    let config = ViewConfig::new(schema, Rc::clone(&backend) as _, backend);
    Ok(config.schemas(Rc::new(move || extension_schema(&schemas).ok())))
}

fn extension_schema(backend: &SettingsAdapter) -> Result<settings::Schema> {
    schema_with_extensions(&backend.extension_specs()).map_err(|e| Error::Settings(e.to_string()))
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;

    #[gpui::test]
    fn a_shell_without_settings_builds_no_view(cx: &mut TestAppContext) {
        let (_root, cx) = cx.add_window_view(|_, _| gpui::Empty);
        let (requests, _queue) = async_channel::unbounded();
        let build = settings_builder(None, Rc::new(SettingsWebviews::new(requests)));
        assert!(cx.update(|window, cx| build(window, cx)).is_none());
    }
}
