use crate::backend::native::ios::uikit_platform::UikitPlatform;
use crate::backend::view_driver::page_control::PageControl;
use crate::backend::view_driver::view_focus::ViewFocus;
use crate::backend::view_driver::view_probe::ViewProbe;
use crate::error::Result;
use crate::hosted_page::view::Id;

impl PageControl for UikitPlatform {
    fn eval(
        &self,
        id: Id,
        script: &str,
    ) -> Result<()> {
        Ok(self.page(id)?.view.evaluate_script(script)?)
    }

    fn navigate(
        &self,
        id: Id,
        url: &str,
    ) -> Result<()> {
        let page = self.page(id)?;
        page.keep_address(url);
        Ok(page.view.load_url(url)?)
    }

    fn readdress(
        &self,
        id: Id,
        url: &str,
    ) -> Result<()> {
        self.page(id)?.keep_address(url);
        Ok(())
    }

    fn zoom(
        &self,
        id: Id,
        factor: f64,
    ) -> Result<()> {
        Ok(self.page(id)?.view.zoom(factor)?)
    }
}

impl ViewProbe for UikitPlatform {
    fn ask(
        &self,
        id: Id,
        script: &str,
        reply: Box<dyn Fn(String) + Send>,
    ) -> Result<()> {
        let page = self.page(id)?;
        Ok(page.view.evaluate_script_with_callback(script, reply)?)
    }
}

impl ViewFocus for UikitPlatform {
    fn focus(
        &self,
        id: Id,
    ) -> Result<()> {
        self.page(id)?.frame.take_keyboard();
        Ok(())
    }

    fn focus_parent(
        &self,
        id: Id,
    ) -> Result<()> {
        self.page(id)?.frame.let_keyboard_go();
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::backend::native::ios::test_support::without_pages;
    use crate::error::Error;

    #[test]
    fn a_page_that_is_gone_is_not_spoken_to() {
        let platform = without_pages();
        let id = Id(4);
        let answers = [
            platform.eval(id, "1"),
            platform.navigate(id, "crowbar://local/"),
            platform.readdress(id, "crowbar://local/"),
            platform.zoom(id, 1.0),
            platform.ask(id, "1", Box::new(|_| {})),
            platform.focus(id),
            platform.focus_parent(id),
        ];
        for answer in answers {
            assert!(matches!(answer, Err(Error::UnknownWebView(Id(4)))));
        }
    }
}
