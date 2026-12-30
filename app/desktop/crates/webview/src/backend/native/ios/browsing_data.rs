use platform::UikitParent;

use crate::backend::native::ios::uikit_platform::UikitPlatform;
use crate::backend::native::kind_builder::scratch_browser_view;
use crate::backend::view_driver::browsing_data::BrowsingData;
use crate::error::Result;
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
        let parent = self
            .last_parent
            .get()
            .and_then(|address| UikitParent::find(address, self.main_thread));
        Ok(scratch_browser_view(parent)?.clear_all_browsing_data()?)
    }
}
