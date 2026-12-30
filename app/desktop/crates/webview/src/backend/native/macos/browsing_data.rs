use std::rc::Rc;

use platform::AppkitParent;

use crate::backend::native::macos::appkit_platform::AppkitPlatform;

use crate::backend::native::kind_builder::scratch_browser_view;
use crate::backend::native::macos::surface::page::Page;
use crate::backend::view_driver::browsing_data::BrowsingData;
use crate::error::Result;
use crate::hosted_page::view::Kind;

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
