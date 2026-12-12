use settings::Block;

use crate::screen::pages::records::extension_state::is_on;
use crate::settings_view::SettingsView;

impl SettingsView {
    pub(crate) fn sync_webview(&mut self) {
        let Some(host) = self.webviews.clone() else {
            return;
        };
        let wanted = self.wanted_webview();
        let wanted_extension = wanted.as_ref().map(|(extension, _)| extension);
        if wanted_extension == self.webview.as_ref() {
            return;
        }
        if let Some(open) = self.webview.take() {
            host.close(&open);
        }
        if let Some((extension, entry)) = wanted {
            host.open(&extension, &entry);
            self.webview = Some(extension);
        }
    }

    pub(crate) fn close_webview(&mut self) {
        let Some(host) = self.webviews.clone() else {
            return;
        };
        if let Some(open) = self.webview.take() {
            host.close(&open);
        }
    }

    fn wanted_webview(&self) -> Option<(String, String)> {
        let page = self.state.page()?;
        page.blocks().iter().find_map(|block| match block {
            Block::Webview(section) if is_on(self.records.as_ref(), section.extension()) => {
                Some((section.extension().to_owned(), section.entry().to_owned()))
            },
            _ => None,
        })
    }
}
