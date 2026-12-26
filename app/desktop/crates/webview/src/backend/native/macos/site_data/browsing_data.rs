use std::rc::Rc;

use platform::AppkitParent;
use wry::{WebView, WebViewBuilder, WebViewBuilderExtDarwin};

use crate::backend::native::macos::appkit_platform::AppkitPlatform;
use crate::backend::native::macos::site_data::data_store::BROWSER_STORE;
use crate::backend::native::macos::surface::page::Page;
use crate::backend::view_driver::browsing_data::BrowsingData;
use crate::error::{Error, Result};
use crate::hosted_page::view::Kind;

fn scratch_browser_view(parent: Option<AppkitParent>) -> Result<WebView> {
    let parent = parent.ok_or(Error::UnsupportedParent("no window hosts a web view yet"))?;
    Ok(WebViewBuilder::new()
        .with_data_store_identifier(BROWSER_STORE)
        .build_as_child(&parent)?)
}

impl BrowsingData for AppkitPlatform {
    fn clear_browsing_data(&self) -> Result<()> {
        let open: Option<Rc<Page>> = {
            let kinds = self.kinds.borrow();
            let views = self.views.borrow();
            kinds
                .iter()
                .find(|(_, kind)| **kind == Kind::Browser)
                .and_then(|(id, _)| views.get(id).cloned())
        };
        if let Some(browser) = open {
            return Ok(browser.view.clear_all_browsing_data()?);
        }
        let parent = self
            .last_parent
            .get()
            .and_then(|address| AppkitParent::find(address, self.main_thread));
        let scratch = scratch_browser_view(parent)?;
        Ok(scratch.clear_all_browsing_data()?)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_scratch_view_needs_a_live_window_to_sit_in() {
        let result = scratch_browser_view(None);
        assert!(
            matches!(result, Err(Error::UnsupportedParent(_))),
            "no window"
        );
    }
}
