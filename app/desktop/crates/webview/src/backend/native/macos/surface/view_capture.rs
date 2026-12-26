use platform::PagePixels;

use crate::backend::native::macos::appkit_platform::AppkitPlatform;
use crate::backend::view_driver::view_capture::{Captured, Revealed, ViewCapture};
use crate::backend::view_driver::view_layout::ViewLayout as _;
use crate::backend::view_driver::view_probe::ViewProbe;
use crate::backend::view_driver::view_window::ViewWindow;
use crate::error::Result;
use crate::hosted_page::view::Id;
use crate::hosted_page::view::Snapshot;
use crate::hosted_page::view::Visibility;

fn snapshot_of(drawn: PagePixels) -> Option<Snapshot> {
    Snapshot::premultiplied((drawn.width, drawn.height), drawn.premultiplied_bgra)
}

impl ViewCapture for AppkitPlatform {
    fn capture(
        &self,
        id: Id,
        done: Captured,
    ) -> Result<()> {
        let page = self.page(id)?;
        page.clip
            .picture(Box::new(move |drawn| done(drawn.and_then(snapshot_of))));
        Ok(())
    }

    fn reveal(
        &self,
        id: Id,
        done: Revealed,
    ) -> Result<()> {
        self.set_visibility(id, Visibility::Shown)?;
        done();
        Ok(())
    }
}

impl ViewWindow for AppkitPlatform {
    fn move_window(
        &self,
        id: Id,
    ) -> Result<()> {
        self.page(id)?.clip.move_window();
        Ok(())
    }
}

impl ViewProbe for AppkitPlatform {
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

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_drawn_page_is_kept_with_straight_alpha_and_a_torn_one_is_refused() {
        let drawn = |premultiplied_bgra| PagePixels {
            width: 1,
            height: 1,
            premultiplied_bgra,
        };
        let half = snapshot_of(drawn(vec![64, 0, 128, 128]));
        assert_eq!(half.map(|shot| shot.bgra), Some(vec![128, 0, 255, 128]));
        assert_eq!(snapshot_of(drawn(vec![0; 3])), None, "torn");
    }
}
