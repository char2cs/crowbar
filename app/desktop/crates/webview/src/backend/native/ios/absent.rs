use crate::backend::desktop::alert_asking::{AlertAsking, ChosenButton};
use crate::backend::desktop::caret_blink::CaretReport;
use crate::backend::desktop::color_scheme::ColorScheme;
use crate::backend::desktop::desktop_settings::DesktopSettings;
use crate::backend::desktop::file_choosing::{ChosenFiles, FileChoosing};
use crate::backend::desktop::menu_popping::{ChosenEntry, MenuPopping};
use crate::backend::desktop::motion_report::MotionReport;
use crate::backend::native::ios::uikit_platform::UikitPlatform;
use crate::backend::view_driver::view_capture::{Captured, Revealed, ViewCapture};
use crate::backend::view_driver::view_layout::ViewLayout as _;
use crate::backend::view_driver::view_window::ViewWindow;
use crate::dialog::alert::AlertRequest;
use crate::dialog::chooser::FileChoice;
use crate::dialog::menu::MenuRequest;
use crate::error::{Error, Result};
use crate::hosted_page::view::{Id, ParentWindow, Visibility};

impl DesktopSettings for UikitPlatform {
    fn follow_caret(
        &self,
        _report: CaretReport,
    ) -> Result<()> {
        Err(Error::Unsupported("the blinking of the caret"))
    }

    fn follow_motion(
        &self,
        report: MotionReport,
    ) -> Result<()> {
        platform::follow_motion(move |preference| report(preference));
        Ok(())
    }

    fn draw_widgets_in(
        &self,
        _scheme: ColorScheme,
    ) -> Result<()> {
        Err(Error::Unsupported("a color scheme for the system's menus"))
    }
}

impl ViewCapture for UikitPlatform {
    fn capture(
        &self,
        _id: Id,
        _done: Captured,
    ) -> Result<()> {
        Err(Error::Unsupported("a picture of a page"))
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

impl ViewWindow for UikitPlatform {
    fn move_window(
        &self,
        _id: Id,
    ) -> Result<()> {
        Err(Error::Unsupported("moving the window"))
    }
}

impl FileChoosing for UikitPlatform {
    fn choose_files(
        &self,
        _parent: ParentWindow,
        _choice: FileChoice,
        _answer: ChosenFiles,
    ) -> Result<()> {
        Err(Error::Unsupported("choosing files"))
    }
}

impl MenuPopping for UikitPlatform {
    fn popup_menu(
        &self,
        _parent: ParentWindow,
        _request: MenuRequest,
        _answer: ChosenEntry,
    ) -> Result<()> {
        Err(Error::Unsupported("a menu"))
    }
}

impl AlertAsking for UikitPlatform {
    fn ask_alert(
        &self,
        _parent: ParentWindow,
        _request: AlertRequest,
        _answer: ChosenButton,
    ) -> Result<()> {
        Err(Error::Unsupported("an alert"))
    }

    fn dismiss_alerts(
        &self,
        _parent: ParentWindow,
    ) -> Result<()> {
        Err(Error::Unsupported("an alert"))
    }

    fn raise_alert(
        &self,
        _parent: ParentWindow,
    ) -> Result<()> {
        Err(Error::Unsupported("an alert"))
    }
}
