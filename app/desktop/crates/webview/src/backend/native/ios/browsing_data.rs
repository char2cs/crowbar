use objc2::MainThreadMarker;
use platform::UikitParent;

use crate::backend::native::ios::uikit_platform::UikitPlatform;
use crate::backend::native::kind_builder::scratch_browser_view;
use crate::backend::view_driver::browsing_data::BrowsingData;
use crate::error::{Error, Result};
use crate::hosted_page::view::Kind;

impl BrowsingData for UikitPlatform {
    fn clear_browsing_data(&self) -> Result<()> {
        let open = {
            let pages = self.pages.borrow();
            let browser = pages.values().find(|page| page.kind == Kind::Browser);
            browser.cloned()
        };
        if let Some(browser) = open {
            return Ok(browser.view.clear_all_browsing_data()?);
        }
        let main_thread = MainThreadMarker::new().ok_or(Error::NotMainThread)?;
        let parent = self
            .last_parent
            .get()
            .and_then(|address| UikitParent::find(address, main_thread));
        Ok(scratch_browser_view(parent)?.clear_all_browsing_data()?)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::backend::native::ios::test_support::without_pages;

    #[test]
    fn data_can_only_be_cleared_where_a_window_hosts_a_page() {
        let scratch = scratch_browser_view(None::<UikitParent>);
        assert!(matches!(scratch, Err(Error::UnsupportedParent(_))));
        let away_from_the_window = without_pages().clear_browsing_data();
        assert!(matches!(away_from_the_window, Err(Error::NotMainThread)));
    }
}
